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
	// frameworkStore imports net/http as a real gin or echo build does, so every row matches against net/http's signature
	// and the framework's together.
	frameworkStore = "package repo\n\nimport (\n\t\"database/sql\"\n\t_ \"net/http\"\n)\n\ntype Store struct{ DB *sql.DB }\n\nfunc (s Store) Find(id string) { s.DB.Query(\"SELECT 1\", id) }\n"
)

func searchFrameworkHandlers(handlers string) projectmodel.LayerBypassResult {
	return searchFrameworkHandlersWith(handlers, nil)
}

// searchFrameworkHandlersWith adds framework files to the stub modules under the roots, as an in-repository fork wired in
// through replace puts them there.
func searchFrameworkHandlersWith(handlers string, framework map[string]string) projectmodel.LayerBypassResult {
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
	for path, contents := range framework {
		snapshot[path] = &fstest.MapFile{Data: []byte(contents)}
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

	// gin's Logger and Recovery return func(*gin.Context) literals, and echo's middleware returns func(echo.Context) error
	// literals. Under the roots, as a fork's module, they are local functions with a handler's signature, but no route of the
	// project serves them.
	DescribeTable("does not take a function that gin or echo itself declares for a source, when the framework's module is under the roots",
		func(framework map[string]string, handlers string, sources []string) {
			result := searchFrameworkHandlersWith(handlers, framework)

			Expect(result.Sources).To(ConsistOf(sources), "got %+v", result.Coverage.Diagnostics)
			if len(sources) == 0 {
				Expect(noSourcesCode(result)).To(HaveLen(1), "the project's own handlers are not recognised, so the cause is said: %+v", result.Coverage.Diagnostics)
			}
		},
		Entry("gin's own handler literal, beside a project handler that returns an error",
			map[string]string{"third_party/gin/logger.go": "package gin\n\nfunc Logger() HandlerFunc { return func(c *Context) {} }\n"},
			"package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c *gin.Context) error { repo.Store{}.Find(\"1\"); return nil }\n",
			[]string{}),
		Entry("echo's own middleware literal in a package under echo, beside an echo handler that returns no error",
			map[string]string{"third_party/echo/middleware/recover.go": "package middleware\n\nimport \"github.com/labstack/echo/v4\"\n\nfunc Recover() echo.HandlerFunc { return func(c echo.Context) error { return nil } }\n"},
			"package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/labstack/echo/v4\"\n\t_ \"github.com/labstack/echo/v4/middleware\"\n)\n\nfunc List(c echo.Context) { repo.Store{}.Find(\"1\") }\n",
			[]string{}),
		Entry("gin's own handler literal, beside a project gin handler, which stays the only source",
			map[string]string{"third_party/gin/logger.go": "package gin\n\nfunc Logger() HandlerFunc { return func(c *Context) {} }\n"},
			"package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c *gin.Context) { repo.Store{}.Find(\"1\") }\n",
			[]string{"example.com/fw/handlers.List"}),
		Entry("a module whose path only begins like gin's, which stays a source of its own",
			map[string]string{
				"third_party/gin-extra/go.mod":   "module github.com/gin-gonic/gin-extra\n\ngo 1.25\n\nrequire github.com/gin-gonic/gin v1.10.0\n\nreplace github.com/gin-gonic/gin => ../gin\n",
				"third_party/gin-extra/extra.go": "package extra\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc Own(c *gin.Context) {}\n",
			},
			"package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c *gin.Context) { repo.Store{}.Find(\"1\") }\n",
			[]string{"example.com/fw/handlers.List", "github.com/gin-gonic/gin-extra.Own"}),
	)

	// Today's behaviour, kept on purpose until sources are recognised by registration (#1276): a companion module of gin
	// under the roots has an import path of its own, so its handler-shaped literal is a source, and it withholds the
	// zero-sources cause for a project whose own handlers are not recognised. Moving this row is part of #1276.
	It("takes a gin companion module's handler-shaped literal for a source when that module is under the roots (#1276)", func() {
		result := searchFrameworkHandlersWith(
			"package handlers\n\nimport (\n\t\"example.com/fw/repo\"\n\n\t\"github.com/gin-gonic/gin\"\n)\n\nfunc List(c *gin.Context) error { repo.Store{}.Find(\"1\"); return nil }\n",
			map[string]string{
				"third_party/gin-contrib-logger/go.mod":    "module github.com/gin-contrib/logger\n\ngo 1.25\n\nrequire github.com/gin-gonic/gin v1.10.0\n\nreplace github.com/gin-gonic/gin => ../gin\n",
				"third_party/gin-contrib-logger/logger.go": "package logger\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc New() gin.HandlerFunc { return func(c *gin.Context) {} }\n",
			})

		Expect(result.Sources).To(ConsistOf("github.com/gin-contrib/logger.New$1"), "got %+v", result.Coverage.Diagnostics)
		Expect(noSourcesCode(result)).To(BeEmpty(), "the companion's literal withholds the zero-sources cause today: %+v", result.Coverage.Diagnostics)
	})
})
