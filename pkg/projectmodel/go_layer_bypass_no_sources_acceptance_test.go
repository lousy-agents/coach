package projectmodel_test

import (
	"context"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const noSourcesStore = `package repo

import "database/sql"

type Store struct{ DB *sql.DB }

func (s Store) Find(id string) { s.DB.Query("SELECT 1", id) }
`

func searchWithHandlers(handlers string) projectmodel.LayerBypassResult {
	return searchWithLayer(handlers, projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}})
}

func searchWithLayer(handlers string, layer projectmodel.BypassLayer) projectmodel.LayerBypassResult {
	snapshot := fstest.MapFS{
		"go.mod":             {Data: []byte("module example.com/nosrc\n\ngo 1.25\n")},
		"handlers/h.go":      {Data: []byte(handlers)},
		"repo/repo.go":       {Data: []byte(noSourcesStore)},
		"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
	}
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
		RequiredLayer: layer,
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

func noSourcesCauses(result projectmodel.LayerBypassResult) []projectmodel.Diagnostic {
	var causes []projectmodel.Diagnostic
	for _, diagnostic := range result.Coverage.Diagnostics {
		if diagnostic.Code == "project_layer_bypass_no_sources" {
			causes = append(causes, diagnostic)
		}
	}
	return causes
}

const frameworkOnlyHandlers = `package handlers

import (
	"example.com/nosrc/repo"
	"example.com/nosrc/service"
)

// Context stands in for a framework's request context, whose handlers the search does not recognise.
type Context struct{}

func Handle(c *Context) {
	repo.Store{}.Find("1")
	service.Unused()
}
`

const netHTTPHandlers = `package handlers

import (
	"net/http"

	"example.com/nosrc/service"
)

func Handle(w http.ResponseWriter, r *http.Request) { service.Unused() }
`

func ptr(s string) *string { return &s }

var _ = Describe("a Go layer-bypass search that finds no route handler says so rather than reading as searched", func() {
	It("names the cause once, with the handler shape the search looks for, when no function has a route handler signature", func() {
		result := searchWithHandlers(`package handlers

import (
	"example.com/nosrc/repo"
	"example.com/nosrc/service"
)

// Context stands in for a framework's request context, whose handlers the search does not recognise.
type Context struct{}

func Handle(c *Context) {
	repo.Store{}.Find("1")
	service.Unused()
}
`)

		Expect(result.Sources).To(BeEmpty())
		causes := noSourcesCauses(result)
		Expect(causes).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
		Expect(causes[0].Message).To(ContainSubstring("func(http.ResponseWriter, *http.Request)"))
		Expect(causes[0].Message).To(HavePrefix("no route handler found (a function with the net/http, gin or echo handler signature); layer bypass was not searched"))
		Expect(result.Coverage.Complete).To(BeFalse(), "no source was searched, so the search did not cover the program")
	})

	It("names nothing when the policy sets no required layer, since no layer-bypass search was asked for", func() {
		result := searchWithLayer(frameworkOnlyHandlers, projectmodel.BypassLayer{})

		Expect(result.Sources).To(BeEmpty())
		Expect(noSourcesCauses(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
	})

	It("names nothing when the sources could not be read, since the load failure is the cause", func() {
		result := searchWithHandlers(frameworkOnlyHandlers + "\nfunc broken() int { return \"not an int\" }\n")

		Expect(result.Sources).To(BeEmpty())
		Expect(result.Coverage.Diagnostics).To(ContainElement(HaveField("Code", "project_callgraph_build_failed")), "the handlers must fail to load, got %+v", result.Coverage.Diagnostics)
		Expect(noSourcesCauses(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
	})

	DescribeTable("names nothing when the module did not load, since a handler may be there and the load failure is the cause",
		func(goMod *string) {
			snapshot := fstest.MapFS{
				"handlers/h.go":      {Data: []byte(netHTTPHandlers)},
				"repo/repo.go":       {Data: []byte(noSourcesStore)},
				"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
			}
			if goMod != nil {
				snapshot["go.mod"] = &fstest.MapFile{Data: []byte(*goMod)}
			}
			result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
				RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(result.Coverage.Complete).To(BeFalse(), "got %+v", result.Coverage)
			Expect(noSourcesCauses(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
		},
		Entry("no go.mod", nil),
		Entry("a go.mod that does not parse", ptr("garbage\n")),
	)

	It("names nothing when a function has the net/http handler signature (the control)", func() {
		result := searchWithHandlers(`package handlers

import (
	"net/http"

	"example.com/nosrc/service"
)

func Handle(w http.ResponseWriter, r *http.Request) { service.Unused() }
`)

		Expect(result.Sources).NotTo(BeEmpty())
		Expect(noSourcesCauses(result)).To(BeEmpty(), "got %+v", result.Coverage.Diagnostics)
	})
})
