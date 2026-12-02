package projectmodel_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const functionValueStore = `package repo

import "database/sql"

type Store struct{ DB *sql.DB }

func (s Store) Find(id string) { s.DB.Query("SELECT 1", id) }
`

const functionValueService = `package service

func Unused() {}

// Run calls f, so a call through it is reached only through the required layer.
func Run(f func(string)) { f("1") }
`

func functionValueSnapshot(handler string) fstest.MapFS {
	return fstest.MapFS{
		"go.mod":             {Data: []byte("module example.com/fv\n\ngo 1.25\n")},
		"handler.go":         {Data: []byte(handler)},
		"repo/repo.go":       {Data: []byte(functionValueStore)},
		"service/service.go": {Data: []byte(functionValueService)},
	}
}

func searchFunctionValues(handler string) projectmodel.LayerBypassResult {
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), functionValueSnapshot(handler), projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

// sitePath is "handler.go:N" for the first line of handler that contains call.
func sitePath(handler, call string) string {
	GinkgoHelper()
	for i, line := range strings.Split(handler, "\n") {
		if strings.Contains(line, call) {
			return fmt.Sprintf("handler.go:%d", i+1)
		}
	}
	Fail("the fixture has no line with " + call)
	return ""
}

func functionValueBounds(result projectmodel.LayerBypassResult) []projectmodel.Diagnostic {
	var bounds []projectmodel.Diagnostic
	for _, diagnostic := range result.Coverage.Diagnostics {
		if diagnostic.Code == "project_layer_bypass_function_value_not_followed" {
			bounds = append(bounds, diagnostic)
		}
	}
	return bounds
}

const functionValueHandlerHead = `package fv

import (
	"net/http"

	"example.com/fv/repo"
	"example.com/fv/service"
)

`

var _ = Describe("a Go handler that reaches a call through a function value is a named bound, not an all-clear (#1208)", func() {
	DescribeTable("the search reports no witness, keeps coverage complete, and names the call it did not follow with the handler that reaches it",
		func(declarations, body, call, caller string) {
			handler := functionValueHandlerHead + declarations + "\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tstore := repo.Store{}\n\t_ = store\n" + body + "\n\tservice.Unused()\n}\n"
			result := searchFunctionValues(handler)

			Expect(result.Witnesses).To(BeEmpty(), "the search does not follow a function value, got %+v", result.Witnesses)
			Expect(result.Coverage.Complete).To(BeTrue(), "a bound never changes completeness, got %+v", result.Coverage.Diagnostics)
			bounds := functionValueBounds(result)
			Expect(bounds).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
			Expect(bounds[0].Path).To(Equal(sitePath(handler, call)))
			Expect(bounds[0].Message).To(And(ContainSubstring("example.com/fv.Handler"), ContainSubstring(caller)))
		},
		Entry("a method value passed as a callback",
			"func run(f func(string)) { f(\"1\") }\n", "\trun(store.Find)", `f("1")`, "example.com/fv.run"),
		Entry("a func-typed struct field",
			"type deps struct{ find func(string) }\n", "\td := deps{find: store.Find}\n\td.find(\"1\")", `d.find("1")`, "example.com/fv.Handler"),
	)

	It("names a call through a function value no handler reaches nowhere", func() {
		handler := functionValueHandlerHead + "func unused(f func()) { f() }\n\nvar _ = unused\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\trepo.Store{}.Find(\"1\")\n\tservice.Unused()\n}\n"
		result := searchFunctionValues(handler)

		Expect(functionValueBounds(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
		Expect(result.Witnesses).To(HaveLen(1), "the direct call still reaches the sink, got %+v", result.Witnesses)
	})

	It("names nothing when the call through a function value is reached only through the required layer", func() {
		handler := functionValueHandlerHead + "func Handler(w http.ResponseWriter, r *http.Request) {\n\tservice.Run(repo.Store{}.Find)\n\tservice.Unused()\n}\n"
		result := searchFunctionValues(handler)

		Expect(functionValueBounds(result)).To(BeEmpty(), "a path through the required layer is not a bypass, got %+v", result.Coverage.Diagnostics)
	})

	It("names a call two handlers reach once, with the first handler by name", func() {
		handler := functionValueHandlerHead + "func run(f func(string)) { f(\"1\") }\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\trun(repo.Store{}.Find)\n\tservice.Unused()\n}\n\nfunc Admin(w http.ResponseWriter, r *http.Request) {\n\trun(repo.Store{}.Find)\n}\n"
		result := searchFunctionValues(handler)

		bounds := functionValueBounds(result)
		Expect(bounds).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
		Expect(bounds[0].Message).To(ContainSubstring("example.com/fv.Admin"), "handlers are named in sorted order, got %s", bounds[0].Message)
	})

	It("names no function-value bound for another unresolved call a handler reaches, an interface call with no implementation", func() {
		handler := functionValueHandlerHead + "type finder interface{ find(id string) }\n\nvar lookup finder\n\nvar _ = repo.Store{}\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tlookup.find(\"1\")\n\tservice.Unused()\n}\n"
		result := searchFunctionValues(handler)

		Expect(result.Coverage.Diagnostics).To(ContainElement(And(
			HaveField("Code", projectmodel.DiagCallUnresolvedInterface),
			HaveField("Path", sitePath(handler, `lookup.find("1")`)),
		)), "the fixture must reach an unresolved call that is not a function value")
		Expect(functionValueBounds(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
	})

	It("does not take a call to a builtin such as len or append for a call through a function value", func() {
		handler := functionValueHandlerHead + "var _ = repo.Store{}\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tids := append([]string{}, r.URL.Path)\n\t_ = len(ids)\n\tservice.Unused()\n}\n"
		result := searchFunctionValues(handler)

		Expect(functionValueBounds(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
		Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		Expect(result.Coverage.Diagnostics).NotTo(ContainElement(And(
			HaveField("Code", projectmodel.DiagCallUnresolvedFunctionValue),
			HaveField("Path", HavePrefix("handler.go:")),
		)), "a builtin has no callee to follow and reaches no sink")
	})
})
