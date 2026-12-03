package projectmodel_test

import (
	"context"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// The stubs stand in for the real modules at their real import paths, so a handler is matched by the package that
// declares its context type, as it would be against the published modules.
const (
	ginStub  = "package gin\n\ntype Context struct{}\n\ntype HandlerFunc func(*Context)\n"
	echoStub = "package echo\n\ntype Context interface{ Path() string }\n\ntype HandlerFunc func(c Context) error\n"
	// localGinStub is a package of the project's own that declares the same names as gin.
	localGinStub = "package gin\n\ntype Context struct{}\n\ntype HandlerFunc func(*Context)\n"

	frameworkGoMod = "module example.com/fw\n\ngo 1.25\n\nrequire (\n\tgithub.com/gin-gonic/gin v1.10.0\n\tgithub.com/labstack/echo/v4 v4.13.0\n)\n\nreplace github.com/gin-gonic/gin => ./third_party/gin\n\nreplace github.com/labstack/echo/v4 => ./third_party/echo\n"
	frameworkStore = "package repo\n\nimport \"database/sql\"\n\ntype Store struct{ DB *sql.DB }\n\nfunc (s Store) Find(id string) { s.DB.Query(\"SELECT 1\", id) }\n"
)

func searchFrameworkHandlers(handlers string) projectmodel.LayerBypassResult {
	snapshot := fstest.MapFS{
		"go.mod":                   {Data: []byte(frameworkGoMod)},
		"third_party/gin/go.mod":   {Data: []byte("module github.com/gin-gonic/gin\n\ngo 1.25\n")},
		"third_party/gin/gin.go":   {Data: []byte(ginStub)},
		"third_party/echo/go.mod":  {Data: []byte("module github.com/labstack/echo/v4\n\ngo 1.25\n")},
		"third_party/echo/echo.go": {Data: []byte(echoStub)},
		"localgin/gin.go":          {Data: []byte(localGinStub)},
		"handlers/h.go":            {Data: []byte(handlers)},
		"repo/repo.go":             {Data: []byte(frameworkStore)},
		"service/service.go":       {Data: []byte("package service\n\nfunc Unused() {}\n")},
	}
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
		Roots:         []string{"."},
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

func noSourcesCode(result projectmodel.LayerBypassResult) []string {
	var codes []string
	for _, diagnostic := range result.Coverage.Diagnostics {
		if diagnostic.Code == projectmodel.DiagLayerBypassNoSources {
			codes = append(codes, diagnostic.Code)
		}
	}
	return codes
}

var _ = Describe("a Go layer-bypass search starts from gin and echo route handlers, matched by the package that declares their context", func() {
	DescribeTable("finds a bypass from a framework handler that reaches a database sink outside the required layer",
		func(handlers, source string) {
			result := searchFrameworkHandlers(handlers)

			Expect(result.Sources).To(ContainElement(source), "got %+v", result.Coverage.Diagnostics)
			Expect(result.Witnesses).To(ContainElement(And(HaveField("Source", source), HaveField("Sink", "(*database/sql.DB).Query"))), "got %+v", result.Coverage.Diagnostics)
			Expect(noSourcesCode(result)).To(BeEmpty())
		},
		Entry("a gin handler, func(*gin.Context)", "package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c *gin.Context) { repo.Store{}.Find(\"1\") }\n", "example.com/fw/handlers.List"),
		Entry("a gin handler written as a literal passed to a router", "package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc Register(route func(string, gin.HandlerFunc)) {\n\troute(\"/\", func(c *gin.Context) { repo.Store{}.Find(\"1\") })\n}\n", "example.com/fw/handlers.Register$1"),
		Entry("an echo handler, func(echo.Context) error", "package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/labstack/echo/v4\"\n)\n\nfunc List(c echo.Context) error { repo.Store{}.Find(\"1\"); return nil }\n", "example.com/fw/handlers.List"),
		Entry("a gin handler declared as a method", "package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\ntype API struct{}\n\nfunc (API) List(c *gin.Context) { repo.Store{}.Find(\"1\") }\n", "(example.com/fw/handlers.API).List"),
	)

	DescribeTable("searches a framework handler that reaches no sink and reports nothing, with complete coverage",
		func(handlers, source string) {
			result := searchFrameworkHandlers(handlers)

			Expect(result.Sources).To(ConsistOf(source))
			Expect(result.Witnesses).To(BeEmpty())
			Expect(noSourcesCode(result)).To(BeEmpty())
			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		},
		Entry("gin", "package handlers\n\nimport (\n\t\"example.com/fw/service\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c *gin.Context) { service.Unused() }\n", "example.com/fw/handlers.List"),
		Entry("echo", "package handlers\n\nimport (\n\t\"example.com/fw/service\"\n\n\t\"github.com/labstack/echo/v4\"\n)\n\nfunc List(c echo.Context) error { service.Unused(); return nil }\n", "example.com/fw/handlers.List"),
	)

	DescribeTable("does not take a function for a framework handler by its names alone, and then says it found no route handler",
		func(handlers string) {
			result := searchFrameworkHandlers(handlers)

			Expect(result.Sources).To(BeEmpty())
			Expect(noSourcesCode(result)).To(HaveLen(1), "got %+v", result.Coverage.Diagnostics)
		},
		Entry("a local package named gin that declares Context and HandlerFunc", "package handlers\n\nimport (\n\t\"example.com/fw/localgin\"\n\t\"example.com/fw/repo\"\n)\n\nfunc List(c *gin.Context) { repo.Store{}.Find(\"1\") }\n"),
		Entry("an echo Context handler that returns no error", "package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/labstack/echo/v4\"\n)\n\nfunc List(c echo.Context) { repo.Store{}.Find(\"1\") }\n"),
		Entry("a handler that takes gin's Context by value", "package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c gin.Context) { repo.Store{}.Find(\"1\") }\n"),
	)
})
