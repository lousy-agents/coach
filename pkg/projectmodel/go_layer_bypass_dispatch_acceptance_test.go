package projectmodel_test

import (
	"context"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const dispatchStoreSource = `package repo

import "database/sql"

type Store struct{ *sql.DB }

type Querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func (s Store) Find(id string) { s.Query("SELECT 1", id) }
`

const dispatchStoreFind = "(example.com/dispatch/repo.Store).Find"

func dispatchSnapshot(handlerSource string) fstest.MapFS {
	return fstest.MapFS{
		"go.mod":             {Data: []byte("module example.com/dispatch\n\ngo 1.25\n")},
		"handler.go":         {Data: []byte(handlerSource)},
		"repo/repo.go":       {Data: []byte(dispatchStoreSource)},
		"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
	}
}

func dispatchHandler(declarations, body string) string {
	return `package dispatch

import (
	"net/http"

	"example.com/dispatch/repo"
	"example.com/dispatch/service"
)

` + declarations + `
func Handler(w http.ResponseWriter, r *http.Request) {
	store := repo.Store{}
` + body + `
	service.Unused()
}
`
}

func searchDispatch(handlerSource string) projectmodel.LayerBypassResult {
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), dispatchSnapshot(handlerSource), projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

func witnessNodeIDs(witness projectmodel.LayerBypassWitness) []string {
	ids := make([]string, len(witness.Path))
	for i, step := range witness.Path {
		ids[i] = step.NodeID
	}
	return ids
}

var _ = Describe("the Go layer-bypass search follows a handler to the database sink through compiler-generated and dynamic calls", func() {
	DescribeTable("when the handler reaches the sink through the construct, the search reports the witness on a complete call graph",
		func(handlerSource string, through []string) {
			result := searchDispatch(handlerSource)

			Expect(result.Witnesses).To(HaveLen(1), "got witnesses %+v, diagnostics %+v", result.Witnesses, result.Coverage.Diagnostics)
			witness := result.Witnesses[0]
			Expect(witness.Source).To(Equal("example.com/dispatch.Handler"))
			Expect(witness.Sink).To(Equal("(*database/sql.DB).Query"))
			want := append(append([]string{"example.com/dispatch.Handler"}, through...), "(*database/sql.DB).Query")
			Expect(witnessNodeIDs(witness)).To(Equal(want))
			for _, step := range witness.Path[:len(witness.Path)-1] {
				Expect(step.Path).NotTo(BeEmpty(), "every step before the sink is a declared function, got %+v", witness.Path)
			}

			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
			Expect(result.Coverage.Counts["underlying_unresolved_call_sites"]).To(BeZero(), "got %+v", result.Coverage.Diagnostics)
			Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagCallUnresolvedSyntheticWrapper)).To(BeFalse())
			Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer)).To(BeFalse())
		},
		Entry("a promoted method through an embedded struct",
			dispatchHandler("type wrapped struct{ repo.Store }\n", `	wrapped{store}.Find("1")`),
			[]string{dispatchStoreFind}),
		Entry("a promoted method through an embedded pointer",
			dispatchHandler("type wrapped struct{ *repo.Store }\n", `	wrapped{&store}.Find("1")`),
			[]string{dispatchStoreFind}),
		Entry("a bound method value",
			dispatchHandler("", "	find := store.Find\n	find(\"1\")"),
			[]string{dispatchStoreFind}),
		Entry("a method expression on the value type",
			dispatchHandler("", `	repo.Store.Find(store, "1")`),
			[]string{dispatchStoreFind}),
		Entry("a method expression on the pointer type",
			dispatchHandler("", `	(*repo.Store).Find(&store, "1")`),
			[]string{dispatchStoreFind}),
		Entry("an interface call whose only implementation is in the snapshot",
			dispatchHandler("type finder interface{ Find(id string) }\n", "	var f finder = store\n	f.Find(\"1\")"),
			[]string{dispatchStoreFind}),
		Entry("a generic function instantiation",
			dispatchHandler("func through[T any](s repo.Store, _ T) { s.Find(\"1\") }\n", `	through(store, 1)`),
			[]string{"example.com/dispatch.through", dispatchStoreFind}),
		Entry("an interface call whose implementation is outside the snapshot",
			dispatchHandler("", "	var q repo.Querier = store.DB\n	q.Query(\"SELECT 1\")"),
			nil),
		Entry("a method value of an interface method",
			dispatchHandler("type finder interface{ Find(id string) }\n", "	var f finder = store\n	find := f.Find\n	find(\"1\")"),
			[]string{dispatchStoreFind}),
		Entry("an interface call whose implementation is promoted from an embedded interface",
			dispatchHandler("type finder interface{ Find(id string) }\n\ntype embedsFinder struct{ finder }\n", "	var f finder = embedsFinder{store}\n	f.Find(\"1\")"),
			[]string{dispatchStoreFind}),
		Entry("a method value of a generic type's method",
			dispatchHandler("type box[T any] struct{ store repo.Store }\n\nfunc (b box[T]) Find(id string) { b.store.Find(id) }\n", "	find := box[int]{store}.Find\n	find(\"1\")"),
			[]string{"(example.com/dispatch.box[T]).Find", dispatchStoreFind}),
		Entry("a deferred method call",
			dispatchHandler("", `	defer store.Find("1")`),
			[]string{dispatchStoreFind}),
		Entry("a method call in a go statement",
			dispatchHandler("", `	go store.Find("1")`),
			[]string{dispatchStoreFind}),
		Entry("a method value of the external sink",
			dispatchHandler("", "	query := store.DB.Query\n	query(\"SELECT 1\")"),
			nil),
	)

	When("the handler calls a method value of an interface method that no type in the program implements", func() {
		It("reports no witness and keeps the unresolved-interface cause", func() {
			result := searchDispatch(dispatchHandler("type locator interface{ Locate(id string) }\n\nfunc lookup() locator { return nil }\n", "	_ = store\n	locate := lookup().Locate\n	locate(\"1\")"))

			Expect(result.Witnesses).To(BeEmpty())
			Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagCallUnresolvedInterface)).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
			Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagCallUnresolvedSyntheticWrapper)).To(BeFalse(), "got %+v", result.Coverage.Diagnostics)
		})
	})
})
