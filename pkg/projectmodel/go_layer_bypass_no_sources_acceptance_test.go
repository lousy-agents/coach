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
	snapshot := fstest.MapFS{
		"go.mod":             {Data: []byte("module example.com/nosrc\n\ngo 1.25\n")},
		"handlers/h.go":      {Data: []byte(handlers)},
		"repo/repo.go":       {Data: []byte(noSourcesStore)},
		"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
	}
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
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

var _ = Describe("a Go layer-bypass search that finds no route handler says so rather than reading as searched", func() {
	It("names the cause once, with the handler shape the search looks for, when no function has the net/http handler signature", func() {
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
	})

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
