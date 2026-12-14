package projectmodel_test

import (
	"context"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const passedValueStore = `package repo

import "database/sql"

type Store struct{ DB *sql.DB }

func (s Store) Find(id string) { s.DB.Query("SELECT 1", id) }

func (s Store) Reload() { s.DB.Query("SELECT 2") }

func (s Store) Close() {}
`

const passedValueService = `package service

import "example.com/pv/repo"

func Unused() {}

func Refresh() { repo.Store{}.Reload() }
`

const passedValueBound = "project_layer_bypass_function_value_passed_not_followed"

func searchPassedValues(handler string) projectmodel.LayerBypassResult {
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), fstest.MapFS{
		"go.mod":             {Data: []byte("module example.com/pv\n\ngo 1.25\n")},
		"handler.go":         {Data: []byte(handler)},
		"repo/repo.go":       {Data: []byte(passedValueStore)},
		"service/service.go": {Data: []byte(passedValueService)},
	}, projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

func passedValueBounds(result projectmodel.LayerBypassResult) []projectmodel.Diagnostic {
	var bounds []projectmodel.Diagnostic
	for _, diagnostic := range result.Coverage.Diagnostics {
		if diagnostic.Code == passedValueBound {
			bounds = append(bounds, diagnostic)
		}
	}
	return bounds
}

const passedValueHandlerHead = `package pv

import (
	"net/http"
	"sort"
	"sync"

	"example.com/pv/repo"
	"example.com/pv/service"
)

var once sync.Once

var _ = sort.Ints

`

func passedValueHandler(declarations, body string) string {
	return passedValueHandlerHead + declarations + "\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tstore := repo.Store{}\n\t_ = store\n" + body + "\n\tservice.Unused()\n}\n"
}

var _ = Describe("a Go handler that hands a function value to code outside the roots is a named bound when the value can reach a sink (#1232, #1239)", func() {
	DescribeTable("the search reports no witness, keeps coverage complete, and names the call once with the function that makes it and the handler that reaches it",
		func(declarations, body, call string) {
			handler := passedValueHandler(declarations, body)
			result := searchPassedValues(handler)

			Expect(result.Witnesses).To(BeEmpty(), "the search does not follow code outside the roots, got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "a bound never changes completeness, got %+v", result.Coverage.Diagnostics)
			bounds := passedValueBounds(result)
			Expect(bounds).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
			Expect(bounds[0].Path).To(Equal(sitePath(handler, call)))
			Expect(bounds[0].Message).To(And(ContainSubstring("in example.com/pv.Handler"), ContainSubstring("reached from example.com/pv.Handler")))
		},
		Entry("a literal handed to sync.Once.Do", "", "\tonce.Do(func() { store.Find(\"1\") })", "once.Do("),
		Entry("a literal with no captured variable", "", "\tonce.Do(func() { repo.Store{}.Reload() })", "once.Do("),
		Entry("a named function", "func setup() { repo.Store{}.Reload() }\n", "\tonce.Do(setup)", "once.Do(setup)"),
		Entry("a method value", "", "\tonce.Do(store.Reload)", "once.Do(store.Reload)"),
		Entry("a method expression", "", "\tonce.Do(repo.Store{}.Reload)", "once.Do(repo.Store{}.Reload)"),
		Entry("a literal that calls a helper reaching the sink", "func helper() { repo.Store{}.Reload() }\n", "\tonce.Do(func() { helper() })", "once.Do("),
	)

	DescribeTable("names nothing new",
		func(declarations, body string) {
			result := searchPassedValues(passedValueHandler(declarations, body))

			Expect(passedValueBounds(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
			Expect(result.Witnesses).To(BeEmpty())
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		},
		Entry("a literal that reaches no sink", "", "\tonce.Do(func() {})"),
		Entry("a plain comparator handed to sort.Slice", "", "\tsort.Slice([]int{}, func(i, j int) bool { return i < j })"),
		Entry("a named function that reaches no sink", "func setup() {}\n", "\tonce.Do(setup)"),
		Entry("a method value that reaches no sink", "", "\tonce.Do(store.Close)"),
		Entry("a literal that reaches the sink only through the required layer", "", "\tonce.Do(func() { service.Refresh() })"),
		Entry("a named function that reaches the sink only through the required layer", "func setup() { service.Refresh() }\n", "\tonce.Do(setup)"),
		Entry("a function in the required layer itself", "", "\tonce.Do(service.Refresh)"),
		Entry("a value handed to a function in the roots", "func run(f func()) { _ = f }\n", "\trun(func() { store.Reload() })"),
	)

	It("names nothing for a call no handler reaches", func() {
		handler := passedValueHandlerHead + "func unused() { once.Do(func() { repo.Store{}.Reload() }) }\n\nvar _ = unused\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tservice.Unused()\n}\n"
		result := searchPassedValues(handler)

		Expect(passedValueBounds(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
	})

	It("leaves a literal with a handler's signature to be searched as a source of its own", func() {
		handler := passedValueHandlerHead + "func Handler(w http.ResponseWriter, r *http.Request) {\n\thttp.HandleFunc(\"/x\", func(w http.ResponseWriter, r *http.Request) { repo.Store{}.Reload() })\n\tservice.Unused()\n}\n"
		result := searchPassedValues(handler)

		Expect(passedValueBounds(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
		Expect(result.Witnesses).To(HaveLen(1), "the literal is a source and reaches the sink itself, got %+v", result.Witnesses)
	})
})
