package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A route registration whose handlers the search does not enter is a handler the search never read, so it records the
// unresolved-handler gap: the bypass search reads incomplete, strict mode exits 3, and no all-clear prints. Before this,
// four of those forms read `complete` with exit 0 and no gap, because they were counted in the all-clear's total (#1230) and
// never reported.

const unenteredGapHead = "import { PrismaClient } from \"@prisma/client\";\nconst prisma = new PrismaClient();\n"

// unenteredGapArrayLib stands in for the standard library's Array, which the fixture projects have none of: a value typed as an array
// can only be judged to hold nothing callable once an Array exists to read its elements through.
const unenteredGapArrayLib = "export {};\ndeclare global {\n  interface Array<T> {\n    [index: number]: T;\n    length: number;\n  }\n}\n"

const unenteredGapSink = "  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n"

// unenteredGapMemberHandler holds a handler in an object's member, which the search never enters.
const unenteredGapMemberHandler = "const handlers = {\n  list: async (req: unknown, res: unknown) => {\n" + unenteredGapSink + "  },\n};\n"

const unenteredGapNamed = "async function h(req: unknown, res: unknown): Promise<void> {\n" + unenteredGapSink + "}\n"

// unenteredGapRouter is the shape of an Express router: it registers routes and mounts others.
const unenteredGapRouter = "interface Router {\n  get(path: string, ...handlers: unknown[]): Router;\n  use(...handlers: unknown[]): Router;\n}\n"

var unenteredGapAllClear = regexp.MustCompile("no direct (layer )?bypass found")

// unenteredGapStrictLine is the one line the text report prints when the strict flag is set and unread route handlers are the only
// incompleteness.
const unenteredGapStrictLine = "the strict flag did not fail on unread route handlers in this release"

const unenteredGapIncompleteHeadline = "project coverage: INCOMPLETE"

type unenteredGapFixture struct {
	name   string
	source string
}

func unenteredGapUnderGapped() []unenteredGapFixture {
	app := func(members string) string {
		return unenteredGapHead + "interface App {\n" + members + "}\ndeclare const app: App;\n"
	}
	const get = "  get(path: string, ...handlers: unknown[]): void;\n"
	return []unenteredGapFixture{
		{"app.use with an inline function and no path", app("  use(...handlers: unknown[]): void;\n") + "app.use(async (req: unknown, res: unknown) => {\n" + unenteredGapSink + "});\n"},
		{"app.use with an inline function expression and no path", app("  use(...handlers: unknown[]): void;\n") + "app.use(async function (req: unknown, res: unknown) {\n" + unenteredGapSink + "});\n"},
		{"app.use with a route path and a named function", app("  use(...handlers: unknown[]): void;\n") + unenteredGapNamed + "app.use(\"/u\", h);\n"},
		{"app.use with a function bound to a const", app("  use(...handlers: unknown[]): void;\n") + "const mw = async (req: unknown, res: unknown): Promise<void> => {\n" + unenteredGapSink + "};\napp.use(mw);\n"},
		{"a route path held in a name of type string", app(get) + "const p: string = String(process.argv[2]);\n" + unenteredGapNamed + "app.get(p, h);\n"},
		{"a route path built by concatenation", app(get) + "const base: string = String(process.argv[2]);\n" + unenteredGapNamed + "app.get(base + \"/u\", h);\n"},
		{"app.route(path).get(handler)", app("  route(path: string): Router;\n") + unenteredGapRouter + unenteredGapNamed + "app.route(\"/u\").get(h);\n"},
		{"app.route with an options object holding a named handler", app("  route(options: { method: string; url: string; handler: unknown }): void;\n") + unenteredGapNamed + "app.route({ method: \"GET\", url: \"/u\", handler: h });\n"},
		{"app.route with an options object holding an inline handler", app("  route(options: { method: string; url: string; handler: unknown }): void;\n") + "app.route({ method: \"GET\", url: \"/u\", handler: async (req: unknown, res: unknown) => {\n" + unenteredGapSink + "} });\n"},
		{"a registration method called through an element access", app(get) + unenteredGapNamed + "app[\"get\"](\"/u\", h);\n"},
		{"app.use of a call to a factory declared in the same file", app("  use(...handlers: unknown[]): void;\n") + "function makeAuth(): (req: unknown, res: unknown, next: () => void) => void {\n  return (req, res, next) => {\n    console.log(req, res);\n    next();\n  };\n}\n" + "app.use(makeAuth());\n"},
		{"app.use with a path and a call to a factory declared in the same file", app("  use(...handlers: unknown[]): void;\n") + "function makeAuth(): (req: unknown, res: unknown, next: () => void) => void {\n  return (req, res, next) => {\n    console.log(req, res);\n    next();\n  };\n}\n" + "app.use(\"/api\", makeAuth());\n"},
		{"app.use of a call to a call on an object declared in the project", app("  use(...handlers: unknown[]): void;\n") + "const auth = { make: (): ((req: unknown) => void) => (req) => console.log(req) };\napp.use(auth.make());\n"},
		{"a registration on a receiver typed any", unenteredGapHead + "declare const app: any;\n" + unenteredGapNamed + "app.get(\"/u\", h);\n"},
	}
}

var _ = Describe("a route registration whose handlers the search does not enter records the unresolved-handler gap (gate 1)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := unenteredGapScan
	bypassFinding := func(report *codesignal.Report) bool {
		return projectChangeRuleIDs(report.ProjectChanges)["architecture.layer_bypass"]
	}

	flipBody := func(fixture unenteredGapFixture) {
		read := scan(fixture.source, nil)

		Expect(read.unresolvedHandlerGaps).To(Equal(1), "one gap for the one registration: %+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(read.allClear).To(BeFalse())
		Expect(read.defaultExit).To(Equal(0), "the default exit code is unchanged")
		Expect(read.text).To(ContainSubstring(unenteredGapIncompleteHeadline), "the exclusion changes no phase: the headline still says incomplete")
		Expect(read.strictExit).To(Equal(0), "changed by the strict exclusion: unread route handlers do not fail the strict flag in this release")
		Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
		Expect(read.strictText).To(ContainSubstring(unenteredGapIncompleteHeadline))
		Expect(read.text).NotTo(ContainSubstring(unenteredGapStrictLine), "no line without the strict flag")
		Expect(read.strictExempt).To(BeTrue())
		Expect(bypassFinding(read.report)).To(BeFalse(), "this change adds no following: the handler stays unread")
	}
	flipArgs := []any{flipBody}
	for _, fixture := range unenteredGapUnderGapped() {
		flipArgs = append(flipArgs, Entry(fixture.name, fixture))
	}
	DescribeTable("reads incomplete, with the gap and the line, and exits 0 under --fail-on-incomplete-coverage", flipArgs...)

	Describe("leaves the readings main already gives as they are", func() {
		It("a member access on a registration: the gap and incomplete; strict exit 0 with the line, changed by the exclusion", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+unenteredGapMemberHandler+"app.get(\"/u\", handlers.list);\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(1))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(0))
			Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
		})

		It("app.use(cors()) followed by app.get: complete, no gap, and the handler's finding is raised", func() {
			read := scan(unenteredGapHead+"import cors from \"cors\";\ninterface App {\n  use(...handlers: unknown[]): void;\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				unenteredGapNamed+"app.use(cors());\napp.get(\"/u\", h);\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(read.strictExit).To(Equal(0))
			Expect(bypassFinding(read.report)).To(BeTrue())
		})

		DescribeTable("package middleware in handler position over-gaps, as it does on main (the middleware box fixes it)",
			func(registration string) {
				read := scan(unenteredGapHead+"import cors from \"cors\";\nimport helmet from \"helmet\";\ninterface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
					unenteredGapNamed+registration, nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(1))
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
				Expect(read.strictExit).To(Equal(0), "changed by the exclusion")
				Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
				Expect(bypassFinding(read.report)).To(BeTrue(), "the handler after the middleware is still read")
			},
			Entry("app.get(path, cors(), h)", "app.get(\"/x\", cors(), h);\n"),
			Entry("app.get(path, helmet(), cors(), h)", "app.get(\"/x\", helmet(), cors(), h);\n"),
		)
	})

	Describe("route handlers the search does not read read incomplete everywhere and never fail the strict flag in this release", func() {
		const expressShape = "import express from \"express\";\nimport cors from \"cors\";\n" +
			"async function exportUsers(req: unknown, res: unknown): Promise<void> {\n" + unenteredGapSink + "}\n" +
			"function mount(app: ReturnType<typeof express>, router: ReturnType<typeof express.Router>): void {\n" +
			"app.use(express.json());\napp.use(cors());\napp.get(\"/health\", (req: unknown, res: { send(body: string): void }) => res.send(\"ok\"));\n" +
			"router.get(\"/\", async (req: unknown, res: unknown) => {\n" + unenteredGapSink + "});\nrouter.get(\"/export\", exportUsers);\n" +
			"app.use(\"/users\", router);\napp.use((err: unknown, req: unknown, res: unknown, next: () => void) => next());\n}\n" +
			"mount(express(), express.Router());\n"
		const fastifyShape = "import fastify from \"fastify\";\nconst app = fastify();\n" +
			"async function exportUsers(req: unknown, reply: unknown): Promise<void> {\n" + unenteredGapSink + "}\n" +
			"app.get(\"/health\", async () => ({ ok: true }));\n" +
			"app.route({ method: \"GET\", url: \"/export\", handler: exportUsers });\n" +
			"app.route({ method: \"GET\", url: \"/inline\", handler: async (req: unknown, reply: unknown) => {\n" + unenteredGapSink + "} });\n"

		DescribeTable("both reference-app shapes with their framework's types not installed name the framework, print no all-clear, and exit 0 under the strict flag",
			func(source, frameworkMessage string) {
				read := scan(unenteredGapHead+source, nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(0), "the framework-types cause already says the routes were not searched, so no registration is named a second time: %+v", read.report.ProjectCoverage.Diagnostics)
				Expect(frameworkTypesMessages(read.report)).To(Equal([]string{frameworkMessage}))
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"), "the framework-types cause is the bypass search's, so reachability reads complete")
				Expect(read.report.ProjectCoverage.Complete).To(BeFalse())
				Expect(read.text).To(ContainSubstring(unenteredGapIncompleteHeadline))
				Expect(read.allClear).To(BeFalse())
				Expect(read.defaultExit).To(Equal(0))
				Expect(read.text).NotTo(ContainSubstring(unenteredGapStrictLine), "no line without the strict flag")
				Expect(read.strictExit).To(Equal(0), "unread route handlers are the one documented exception to the strict flag in this release")
				Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
				Expect(read.strictExempt).To(BeTrue())
				Expect(bypassFinding(read.report)).To(BeFalse())
			},
			Entry("an Express-shaped app with the framework's types not installed", expressShape,
				"types for express were not available to the scan (imported by pkg/handlers/r.ts); routes registered on it were not searched"),
			Entry("a Fastify-shaped app with the framework's types not installed", fastifyShape,
				"types for fastify were not available to the scan (imported by pkg/handlers/r.ts); routes registered on it were not searched"),
		)

		It("another incompleteness cause alone, a dynamic import called inside an entered handler, exits 3 under the strict flag and prints no line", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				"async function h(req: unknown, res: unknown): Promise<void> {\n  const m = await import(\"./other\");\n  console.log(await m.other(), req, res);\n}\napp.get(\"/u\", h);\n",
				map[string]string{"pkg/handlers/other.ts": "export async function other(): Promise<number> {\n  return 1;\n}\n"})

			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.defaultExit).To(Equal(0))
			Expect(read.strictExit).To(Equal(3))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine))
			Expect(read.strictExempt).To(BeFalse())
		})

		It("unread route handlers beside another incompleteness cause exit 3 under the strict flag and print no line", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				"async function h(req: unknown, res: unknown): Promise<void> {\n  const m = await import(\"./other\");\n  console.log(await m.other(), req, res);\n}\napp.get(\"/u\", h);\n"+
				unenteredGapMemberHandler+"app.get(\"/inline\", handlers.list);\n",
				map[string]string{"pkg/handlers/other.ts": "export async function other(): Promise<number> {\n  return 1;\n}\n"})

			Expect(read.unresolvedHandlerGaps).To(Equal(1))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(3))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine))
			Expect(read.strictExempt).To(BeFalse())
		})

		It("a route handler resolved through a dynamic import is not the excluded cause: it exits 3 under the strict flag", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				"app.get(\"/lazy\", async (req: unknown, res: unknown) => {\n  const users = await import(\"./other\");\n  console.log(users, req, res);\n});\n",
				map[string]string{"pkg/handlers/other.ts": "export const other = 1;\n"})

			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(3))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine))
		})

		It("an unread route handler beside a handler resolved through a dynamic import exits 3 under the strict flag and prints no line", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				unenteredGapMemberHandler+"app.get(\"/inline\", handlers.list);\n"+
				"app.get(\"/lazy\", async (req: unknown, res: unknown) => {\n  const users = await import(\"./other\");\n  console.log(users, req, res);\n});\n",
				map[string]string{"pkg/handlers/other.ts": "export const other = 1;\n"})

			Expect(read.unresolvedHandlerGaps).To(Equal(1))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(3))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine))
			Expect(read.strictExempt).To(BeFalse())
		})

		It("unread route handlers beside a required layer that matches nothing exit 3 under the strict flag and print no line", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				unenteredGapMemberHandler+"app.get(\"/inline\", handlers.list);\n",
				map[string]string{"project.json": strings.Replace(tsLayerBypassRequiredConfigJSON, `"prefixes":["pkg/service"]`, `"prefixes":["pkg/absent"]`, 1)})

			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(3))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine))
			Expect(read.strictExempt).To(BeFalse())
		})

		It("unread route handlers beside an incomplete project model exit 3 under the strict flag and print no line", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
				unenteredGapMemberHandler+"app.get(\"/inline\", handlers.list);\n",
				map[string]string{"pkg/handlers/legacy.js": "module.exports = {};\n", "tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["pkg/**/*"]}`})

			Expect(read.report.ProjectProvenance.Head.Coverage.Model).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(3))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine))
			Expect(read.strictExempt).To(BeFalse())
		})
	})

	Describe("a call in handler position of a use call is silent only when its callee is positively package code", func() {
		const use = "interface App {\n  use(...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"
		const factory = "export function makeAuth(): (req: unknown, res: unknown, next: () => void) => void {\n  return (req, res, next) => {\n    console.log(req, res);\n    next();\n  };\n}\n"
		const aliasTSConfig = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","baseUrl":".","paths":{"@acme/auth":["packages/auth/index.ts"],"@alias/auth":["pkg/handlers/auth.ts"]}}}`

		type form struct {
			name, source string
			extra        map[string]string
		}
		flagged := []form{
			{"a factory imported from a first-party file", "import { makeAuth } from \"./auth\";\n" + use + "app.use(makeAuth());\n", map[string]string{"pkg/handlers/auth.ts": factory}},
			{"a factory from a workspace package that the manifest declares", "import { makeAuth } from \"@acme/auth\";\n" + use + "app.use(makeAuth());\n",
				map[string]string{"tsconfig.json": aliasTSConfig, "packages/auth/index.ts": factory}},
			{"a factory behind a path alias the manifest does not declare", "import { makeAuth } from \"@alias/auth\";\n" + use + "app.use(makeAuth());\n",
				map[string]string{"tsconfig.json": aliasTSConfig, "pkg/handlers/auth.ts": factory}},
			{"a factory from a package the manifest does not list and nothing resolves", "import { makeAuth } from \"not-declared\";\n" + use + "app.use(makeAuth());\n", nil},
			{"a router factory mounted on a path", "interface Router {\n  get(path: string, ...handlers: unknown[]): Router;\n}\ndeclare function makeRouter(): Router;\n" + use + "app.use(\"/api\", makeRouter());\n", nil},
		}
		controls := []form{
			{"a call to a declared dependency", "import cors from \"cors\";\n" + use + "app.use(cors());\n", nil},
			{"a call to a declared dependency, after a path", "import cors from \"cors\";\n" + use + "app.use(\"/x\", cors());\n", nil},
			{"a call to a Node built-in", "import { createRequire } from \"node:module\";\n" + use + "app.use(createRequire(\"/\"));\n", nil},
			{"a router held in a name, mounted on a path", "interface Router {\n  get(path: string, ...handlers: unknown[]): Router;\n}\ndeclare const router: Router;\n" + use + "app.use(\"/api\", router);\n", nil},
		}

		flaggedBody := func(f form) {
			read := scan(unenteredGapHead+f.source, f.extra)

			Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(0), "changed by the exclusion")
			Expect(read.strictText).To(ContainSubstring(unenteredGapStrictLine))
			Expect(read.allClear).To(BeFalse())
		}
		controlBody := func(f form) {
			read := scan(unenteredGapHead+f.source, f.extra)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(read.strictExit).To(Equal(0))
			Expect(read.strictText).NotTo(ContainSubstring(unenteredGapStrictLine), "a complete search prints no line")
		}
		flaggedArgs, controlArgs := []any{flaggedBody}, []any{controlBody}
		for _, f := range flagged {
			flaggedArgs = append(flaggedArgs, Entry(f.name, f))
		}
		for _, f := range controls {
			controlArgs = append(controlArgs, Entry(f.name, f))
		}
		DescribeTable("a callee that is not positively a package is a handler the search left unread: the gap", flaggedArgs...)
		DescribeTable("a callee that is a package, and a router mounted by name, leave no gap", controlArgs...)
	})

	Describe("does not gap what is not a handler the search left unread", func() {
		It("a router mounted on a path: its own routes are registrations, and they are read", func() {
			read := scan(unenteredGapHead+unenteredGapRouter+"interface App extends Router {\n}\ndeclare const app: App;\ndeclare const router: Router;\n"+unenteredGapNamed+
				"router.get(\"/x\", h);\napp.use(\"/api\", router);\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(BeElementOf("complete", "bounded"))
			Expect(read.strictExit).To(Equal(0))
			Expect(bypassFinding(read.report)).To(BeTrue(), "the router's route is searched")
		})

		It("a router from express.Router(), mounted without a path", func() {
			read := scan(unenteredGapHead+"import express from \"express\";\nconst app = express();\nconst router = express.Router();\n"+unenteredGapNamed+
				"router.get(\"/x\", h);\napp.use(router);\n", map[string]string{
				"vendor/express/package.json": `{"name":"express","main":"index"}`,
				"vendor/express/index.ts": "export interface Router {\n  get(path: string, ...handlers: unknown[]): Router;\n  use(...handlers: unknown[]): Router;\n}\n" +
					"interface Express extends Router {\n}\ninterface Factory {\n  (): Express;\n  Router(): Router;\n}\ndeclare const express: Factory;\nexport default express;\n",
			})

			Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(bypassFinding(read.report)).To(BeTrue())
		})

		DescribeTable("a use call with nothing in it that is a function",
			func(registration string) {
				read := scan(unenteredGapHead+"import statics from \"serve-static\";\ninterface Plugin {\n  name: string;\n}\ndeclare const plugin: Plugin;\ninterface App {\n  use(...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+registration, nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(0))
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			},
			Entry("a call result", "app.use(statics(\"public\"));\n"),
			Entry("an object that is not a function, as an i18n plugin is", "app.use(plugin);\n"),
			Entry("a string", "app.use(\"/static\");\n"),
		)

		DescribeTable("a first argument that is a handler and not a path is never read as a path",
			func(registration string) {
				read := scan(unenteredGapHead+"interface App {\n  get(...args: unknown[]): void;\n  use(...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
					unenteredGapNamed+registration, nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
				Expect(read.strictExit).To(Equal(0))
			},
			Entry("app.get(h): no path and no second argument, so not a registration", "app.get(h);\n"),
			Entry("app.get(h, 1): a function where the path belongs", "app.get(h, 1);\n"),
		)

		DescribeTable("a path expression whose type is any or unknown is not read as a string path, and the registration is left uncounted as on main",
			func(declaration string) {
				read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"+
					declaration+unenteredGapNamed+"app.get(p, h);\n", nil)

				Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
				Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			},
			Entry("typed any", "declare const p: any;\n"),
			Entry("untyped, from JSON.parse", "const p = JSON.parse(String(process.argv[2]));\n"),
		)

		It("a string-typed first argument of a method that is not a registration method", func() {
			read := scan(unenteredGapHead+"declare const store: { has(key: string, fallback: unknown): boolean };\nconst key: string = String(process.argv[2]);\nconsole.log(store.has(key, 1));\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		})
	})
})

func unenteredGapRepo(source string, extra map[string]string) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	commitFile(repo, "package.json", fmt.Sprintf(`{"dependencies":{"cors":"^2.8.5","helmet":"^8.0.0","express":"^5.1.0","fastify":"^5.0.0","serve-static":"^1.15.0","@acme/auth":"workspace:*"},"devDependencies":{"typescript":%q}}`, realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
	commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
	commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
	commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
	commitFile(repo, "pkg/handlers/r.ts", source)
	if _, overridden := extra["pkg/handlers/health.ts"]; !overridden {
		commitFile(repo, "pkg/handlers/health.ts", tsEnteredHealthRouteFile)
	}
	for name, contents := range extra {
		commitFile(repo, name, contents)
	}
	if _, overridden := extra["project.json"]; !overridden {
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
	}
	installRealTypescriptCompiler(repo, true)
	return repo
}

type unenteredGapReading struct {
	report                  *codesignal.Report
	defaultExit, strictExit int
	allClear                bool
	unresolvedHandlerGaps   int
	text                    string
	strictText              string
	strictExempt            bool
}

func unenteredGapScan(source string, extra map[string]string) unenteredGapReading {
	GinkgoHelper()
	return unenteredGapReadRepo(unenteredGapRepo(source, extra))
}

func unenteredGapReadRepo(repo string) unenteredGapReading {
	GinkgoHelper()
	base := []string{"--project-config", "project.json", "--project-language", "typescript"}
	text, _, defaultExit := runCoachCodesignalBaselineRaw(repo, append(base, "--format=text")...)
	strictText, _, strictExit := runCoachCodesignalBaselineRaw(repo, append(base, "--format=text", "--fail-on-incomplete-coverage")...)
	stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, append(base, "--format=json")...)
	Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
	report := decodeCoachReport(stdout)
	Expect(report.ProjectCoverage).NotTo(BeNil())
	var raw struct {
		ProjectProvenance struct {
			Head struct {
				Coverage struct {
					BypassStrictExempt bool `json:"bypass_strict_exempt"`
				} `json:"coverage"`
			} `json:"head"`
		} `json:"project_provenance"`
	}
	Expect(json.Unmarshal(stdout, &raw)).To(Succeed())
	return unenteredGapReading{report, defaultExit, strictExit, unenteredGapAllClear.Match(text),
		countProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap"), string(text), string(strictText),
		raw.ProjectProvenance.Head.Coverage.BypassStrictExempt}
}
