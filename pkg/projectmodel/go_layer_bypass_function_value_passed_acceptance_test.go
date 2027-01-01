package projectmodel_test

import (
	"context"
	"strings"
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
	return searchPassedValuesWith(handler, "module example.com/pv\n\ngo 1.25\n", nil)
}

func searchPassedValuesWith(handler, goMod string, extra fstest.MapFS) projectmodel.LayerBypassResult {
	files := fstest.MapFS{
		"go.mod":             {Data: []byte(goMod)},
		"handler.go":         {Data: []byte(handler)},
		"repo/repo.go":       {Data: []byte(passedValueStore)},
		"service/service.go": {Data: []byte(passedValueService)},
	}
	for name, file := range extra {
		files[name] = file
	}
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), files, projectmodel.LayerBypassOptions{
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
		Entry("a literal chosen between two in a local variable", "", "\tvar f func()\n\tif r.URL.Path == \"/a\" {\n\t\tf = func() { store.Reload() }\n\t} else {\n\t\tf = func() { store.Find(\"1\") }\n\t}\n\tonce.Do(f)", "once.Do(f)"),
		Entry("a literal held in a local variable", "", "\tf := func() { store.Reload() }\n\tonce.Do(f)", "once.Do(f)"),
		Entry("a literal that calls the database directly", "", "\tonce.Do(func() { store.DB.Exec(\"DELETE FROM t\") })", "once.Do("),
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
		Entry("a literal handed to a method of an interface", "type runner interface{ Run(func()) }\n", "\tvar rn runner\n\trn.Run(func() { store.Reload() })"),
		Entry("a literal handed to a function value that is called", "var pick func(func())\n", "\tpick(func() { store.Reload() })"),
		Entry("a literal handed to a method expression of an interface nothing implements", "type runner interface{ Run(func()) }\n", "\trunner.Run(nil, func() { store.Reload() })"),
		Entry("a bound method value of an interface nothing implements", "type closer interface{ Close() }\n", "\tvar c closer\n\tonce.Do(c.Close)"),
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

	It("names a call to a third-party module's function that runs the value", func() {
		handler := passedValueHandlerHead + "func Handler(w http.ResponseWriter, r *http.Request) {\n\tstore := repo.Store{}\n\tvar g ext.Group\n\tg.Go(func() { store.Reload() })\n\tservice.Unused()\n}\n"
		handler = strings.Replace(handler, "\t\"sync\"\n", "\t\"sync\"\n\n\t\"example.com/ext\"\n", 1)
		result := searchPassedValuesWith(handler, "module example.com/pv\n\ngo 1.25\n\nrequire example.com/ext v0.0.0\n\nreplace example.com/ext => ./ext\n", fstest.MapFS{
			"ext/go.mod": {Data: []byte("module example.com/ext\n\ngo 1.25\n")},
			"ext/ext.go": {Data: []byte("package ext\n\ntype Group struct{}\n\nfunc (g *Group) Go(f func()) { f() }\n")},
		})

		Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
		Expect(passedValueBounds(result)).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
	})
})
