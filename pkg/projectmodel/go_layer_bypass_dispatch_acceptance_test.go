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

		Entry("a method value of an interface method",
			dispatchHandler("type finder interface{ Find(id string) }\n", "	var f finder = store\n	find := f.Find\n	find(\"1\")"),
			[]string{dispatchStoreFind}),
		Entry("an interface call whose implementation is promoted from an embedded interface",
			dispatchHandler("type finder interface{ Find(id string) }\n\ntype embedsFinder struct{ finder }\n", "	var f finder = embedsFinder{store}\n	f.Find(\"1\")"),
			[]string{dispatchStoreFind}),
		Entry("a method value of a generic type's method",
			dispatchHandler("type box[T any] struct{ store repo.Store }\n\nfunc (b box[T]) Find(id string) { b.store.Find(id) }\n", "	find := box[int]{store}.Find\n	find(\"1\")"),
			[]string{"(example.com/dispatch.box[T]).Find", dispatchStoreFind}),
		Entry("an interface call through a type parameter whose only type argument is an unexported type",
			dispatchHandler("type locator interface{ Locate(id string) }\n\ntype local struct{ store repo.Store }\n\nfunc (l local) Locate(id string) { l.store.Find(id) }\n\nfunc call[T locator](t T) { t.Locate(\"1\") }\n", "	call(local{store})"),
			[]string{"example.com/dispatch.call", "(example.com/dispatch.local).Locate", dispatchStoreFind}),
		Entry("an interface call on a value converted to the interface only inside a generic function",
			dispatchHandler("type locator interface{ Locate(id string) }\n\ntype local struct{ store repo.Store }\n\nfunc (l local) Locate(id string) { l.store.Find(id) }\n\nfunc asLocator[T locator](t T) locator { return t }\n", "	asLocator(local{store}).Locate(\"1\")"),
			[]string{"(example.com/dispatch.local).Locate", dispatchStoreFind}),
		Entry("an interface call on a generic type converted to the interface only inside a generic function",
			dispatchHandler("type locator interface{ Locate(id string) }\n\ntype box[T any] struct{ store repo.Store }\n\nfunc (b *box[T]) Locate(id string) { b.store.Find(id) }\n\nfunc newLocator[T any](s repo.Store) locator { return &box[T]{s} }\n", "	newLocator[int](store).Locate(\"1\")"),
			[]string{"(*example.com/dispatch.box[T]).Locate", dispatchStoreFind}),
		Entry("an interface call through a constraint on an instantiated generic type",
			dispatchHandler("type locator interface{ Locate(id string) }\n\ntype gbox[T any] struct{ store repo.Store }\n\nfunc (g gbox[T]) Locate(id string) { g.store.Find(id) }\n\nfunc call[L locator](l L) { l.Locate(\"1\") }\n", "	call(gbox[int]{store})"),
			[]string{"example.com/dispatch.call", "(example.com/dispatch.gbox[T]).Locate", dispatchStoreFind}),
		Entry("an interface call on an instantiated generic type whose method a generic function also calls directly",
			dispatchHandler("type locator interface{ Locate(id string) }\n\ntype box[T any] struct{ store repo.Store }\n\nfunc (b box[T]) Locate(id string) { b.store.Find(id) }\n\nfunc direct[T any](b box[T]) { b.Locate(\"2\") }\n", "	var l locator = box[int]{store}\n	l.Locate(\"1\")"),
			[]string{"(example.com/dispatch.box[T]).Locate", dispatchStoreFind}),
		Entry("an interface call through an unexported method of the handler's own package",
			dispatchHandler("type finder interface{ find(id string) }\n\ntype local struct{ store repo.Store }\n\nfunc (l local) find(id string) { l.store.Find(id) }\n", "	var f finder = local{store}\n	f.find(\"1\")"),
			[]string{"(example.com/dispatch.local).find", dispatchStoreFind}),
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

	When("an interface's unexported method is spelled like an unexported method of another package on a type that embeds the implementation", func() {
		It("dispatches only to the method of the interface's own package, so the other package's sink call is no witness", func() {
			snapshot := fstest.MapFS{
				"go.mod": {Data: []byte("module example.com/dispatch\n\ngo 1.25\n")},
				"handler.go": {Data: []byte(`package dispatch

import (
	"net/http"

	"example.com/dispatch/other"
	"example.com/dispatch/runner"
	"example.com/dispatch/service"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	runner.Run(other.Shadow{})
	service.Unused()
}
`)},
				"runner/runner.go":   {Data: []byte("package runner\n\ntype Task interface{ run() }\n\ntype Base struct{}\n\nfunc (Base) run() {}\n\nfunc Run(t Task) { t.run() }\n")},
				"other/other.go":     {Data: []byte("package other\n\nimport (\n\t\"database/sql\"\n\n\t\"example.com/dispatch/runner\"\n)\n\ntype Shadow struct{ runner.Base }\n\nfunc (Shadow) run() {\n\tvar db *sql.DB\n\tdb.Query(\"SELECT 1\")\n}\n")},
				"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
			}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Witnesses).To(BeEmpty(), "other.Shadow.run is not runner.Task.run, got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		})
	})

	When("the handler holds only a decorator in the required layer that wraps the store behind the same interface", func() {
		It("reports no high-confidence witness through the store, because every call the handler makes passes through the decorator", func() {
			snapshot := fstest.MapFS{
				"go.mod":             {Data: []byte("module example.com/dispatch\n\ngo 1.25\n")},
				"handler.go":         {Data: []byte("package dispatch\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/dispatch/service\"\n)\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tservice.New().Find(\"1\")\n}\n")},
				"repo/repo.go":       {Data: []byte("package repo\n\nimport \"database/sql\"\n\ntype Finder interface{ Find(id string) }\n\ntype Store struct{ *sql.DB }\n\nfunc (s Store) Find(id string) { s.Query(\"SELECT 1\", id) }\n")},
				"service/service.go": {Data: []byte("package service\n\nimport \"example.com/dispatch/repo\"\n\ntype Cached struct{ Next repo.Finder }\n\nfunc (c Cached) Find(id string) { c.Next.Find(id) }\n\nfunc New() repo.Finder { return Cached{Next: repo.Store{}} }\n")},
			}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Witnesses).NotTo(ContainElement(HaveField("Confidence", projectmodel.LayerBypassConfidenceHigh)), "no execution reaches the store without the decorator, got %+v", result.Witnesses)
		})
	})

	When("the handler calls an interface method that two types implement, both reaching the store outside the required layer", func() {
		It("reports no witness, because the search does not choose between the implementations", func() {
			result := searchDispatch(dispatchHandler(
				"type locator interface{ Locate(id string) }\n\ntype primary struct{ store repo.Store }\n\nfunc (p primary) Locate(id string) { p.store.Find(id) }\n\ntype replica struct{ store repo.Store }\n\nfunc (r replica) Locate(id string) { r.store.Find(id) }\n\nfunc pick(primaryFirst bool, s repo.Store) locator {\n\tif primaryFirst {\n\t\treturn primary{s}\n\t}\n\treturn replica{s}\n}\n",
				"	pick(r == nil, store).Locate(\"1\")"))

			Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "the bound is a stated limit of the search, not a gap in what it read: %+v", result.Coverage.Diagnostics)
			Expect(result.Coverage.Counts["underlying_unresolved_call_sites"]).To(BeZero(), "the bound adds no per-site diagnostic: %+v", result.Coverage.Diagnostics)
		})
	})

	When("the handler calls an interface method that a first-party type and an external type implement, and only the first-party one reaches the store", func() {
		It("reports no witness, because the value may be the external type", func() {
			result := searchDispatch(`package dispatch

import (
	"net/http"
	"strings"

	"example.com/dispatch/repo"
	"example.com/dispatch/service"
)

type sizer interface{ Len() int }

type rows struct{ store repo.Store }

func (r rows) Len() int { r.store.Find("1"); return 0 }

var _ sizer = &strings.Builder{}

func Handler(w http.ResponseWriter, r *http.Request) {
	var s sizer = rows{repo.Store{}}
	s.Len()
	service.Unused()
}
`)

			Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		})
	})

	When("the only other implementation of the handler's interface is a fake declared in a _test.go file", func() {
		It("reports the witness through the one implementation the program holds, because test files are not loaded at any scope", func() {
			snapshot := dispatchSnapshot(dispatchHandler(
				"type locator interface{ Locate(id string) }\n\ntype local struct{ store repo.Store }\n\nfunc (l local) Locate(id string) { l.store.Find(id) }\n",
				"	var l locator = local{store}\n	l.Locate(\"1\")"))
			snapshot["handler_test.go"] = &fstest.MapFile{Data: []byte("package dispatch\n\ntype fakeLocator struct{}\n\nfunc (fakeLocator) Locate(id string) {}\n\nvar _ locator = fakeLocator{}\n")}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Witnesses).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
			Expect(witnessNodeIDs(result.Witnesses[0])).To(Equal([]string{"example.com/dispatch.Handler", "(example.com/dispatch.local).Locate", dispatchStoreFind, "(*database/sql.DB).Query"}))
		})
	})

	When("the handler calls an interface method whose only implementations, in the loaded program, are pinned sinks outside the snapshot", func() {
		It("reports the interface method as the sink and names every implementation, without choosing one", func() {
			result := searchDispatch(dispatchHandler("", "	var q repo.Querier = store.DB\n	q.Query(\"SELECT 1\")"))

			Expect(result.Witnesses).To(HaveLen(1), "got %+v, diagnostics %+v", result.Witnesses, result.Coverage.Diagnostics)
			Expect(result.Witnesses[0].Sink).To(Equal("(example.com/dispatch/repo.Querier).Query"))
			Expect(result.Witnesses[0]).To(HaveField("SinkImplementations", Equal([]string{"(*database/sql.DB).Query", "(*database/sql.Tx).Query"})))
		})
	})

	When("the handler and the required layer call one generic function with different type arguments, and only the required layer's reaches the store", func() {
		It("reports no witness, because the handler's instantiation never calls the store", func() {
			snapshot := dispatchSnapshot(`package dispatch

import (
	"net/http"

	"example.com/dispatch/gen"
	"example.com/dispatch/service"
)

type memory struct{}

func (memory) Find(id string) {}

func Handler(w http.ResponseWriter, r *http.Request) {
	gen.Run(memory{}, "1")
	service.Load()
}
`)
			snapshot["gen/gen.go"] = &fstest.MapFile{Data: []byte("package gen\n\ntype Finder interface{ Find(id string) }\n\nfunc Run[T Finder](t T, id string) { t.Find(id) }\n")}
			snapshot["service/service.go"] = &fstest.MapFile{Data: []byte("package service\n\nimport (\n\t\"example.com/dispatch/gen\"\n\t\"example.com/dispatch/repo\"\n)\n\nfunc Load() { gen.Run(repo.Store{}, \"1\") }\n")}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Witnesses).To(BeEmpty(), "Run[memory] does not call repo.Store.Find, got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		})
	})

	DescribeTable("when the handler calls an interface method that a standard-library type implements beside a first-party type that reaches the store, the search reports no witness, because the value may be the standard-library type",
		func(body string) {
			snapshot := fstest.MapFS{
				"go.mod": {Data: []byte("module example.com/closer\n\ngo 1.25\n")},
				"handler.go": {Data: []byte(`package closer

import (
	"io"
	"net/http"

	"example.com/closer/repo"
	"example.com/closer/service"
)

var _ io.Closer

func Handler(w http.ResponseWriter, r *http.Request) {
` + body + `
	service.Unused()
}
`)},
				"repo/tx.go":         {Data: []byte("package repo\n\nimport \"database/sql\"\n\ntype Tx struct{ DB *sql.DB }\n\nfunc (t *Tx) Read(p []byte) (int, error) { return 0, nil }\n\nfunc (t *Tx) Close() error {\n\tt.DB.Exec(\"COMMIT\")\n\treturn nil\n}\n")},
				"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
			}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		},
		Entry("a deferred r.Body.Close()", "	defer r.Body.Close()\n	_ = repo.Tx{}"),
		Entry("an io.Closer holding the request body", "	var c io.Closer = r.Body\n	c.Close()\n	_ = repo.Tx{}"),
	)

	When("the handler asserts its ResponseWriter to an interface that only a standard-library pointer receiver and a first-party type that reaches the store implement", func() {
		It("reports no witness, because the value may be the standard-library response", func() {
			snapshot := fstest.MapFS{
				"go.mod": {Data: []byte("module example.com/flusher\n\ngo 1.25\n")},
				"handler.go": {Data: []byte(`package flusher

import (
	"net/http"

	"example.com/flusher/repo"
	"example.com/flusher/service"
)

var _ = repo.Buf{}

func Handler(w http.ResponseWriter, r *http.Request) {
	if f, ok := w.(interface{ Flush() }); ok {
		f.Flush()
	}
	service.Unused()
}
`)},
				"repo/buf.go":        {Data: []byte("package repo\n\nimport \"database/sql\"\n\ntype Buf struct{ DB *sql.DB }\n\nfunc (b Buf) Flush() { b.DB.Exec(\"COMMIT\") }\n")},
				"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
			}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Witnesses).To(BeEmpty(), "net/http's response implements Flush through its pointer receiver, got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		})
	})
})
