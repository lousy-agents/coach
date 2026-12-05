package main

import (
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A route registration whose handlers the search does not enter is a handler the search never read, so it records the
// unresolved-handler gap: the bypass search reads incomplete, strict mode exits 3, and no all-clear prints. Before this,
// four of those forms read `complete` with exit 0 and no gap, because they were counted in the all-clear's total (#1230) and
// never reported.

const unenteredGapHead = "import { PrismaClient } from \"@prisma/client\";\nconst prisma = new PrismaClient();\n"

const unenteredGapSink = "  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n"

const unenteredGapNamed = "async function h(req: unknown, res: unknown): Promise<void> {\n" + unenteredGapSink + "}\n"

// unenteredGapRouter is the shape of an Express router: it registers routes and mounts others.
const unenteredGapRouter = "interface Router {\n  get(path: string, ...handlers: unknown[]): Router;\n  use(...handlers: unknown[]): Router;\n}\n"

var unenteredGapAllClear = regexp.MustCompile("no direct (layer )?bypass found")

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
		{"a registration on a receiver typed any", unenteredGapHead + "declare const app: any;\n" + unenteredGapNamed + "app.get(\"/u\", h);\n"},
	}
}

var _ = Describe("a route registration whose handlers the search does not enter records the unresolved-handler gap (gate 1)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	repoWith := func(source string, extra map[string]string) string {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "pkg/handlers/r.ts", source)
		for name, contents := range extra {
			commitFile(repo, name, contents)
		}
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)
		return repo
	}

	type reading struct {
		report                  *codesignal.Report
		defaultExit, strictExit int
		allClear                bool
		unresolvedHandlerGaps   int
	}
	scan := func(source string, extra map[string]string) reading {
		GinkgoHelper()
		repo := repoWith(source, extra)
		base := []string{"--project-config", "project.json", "--project-language", "typescript"}
		text, _, defaultExit := runCoachCodesignalBaselineRaw(repo, append(base, "--format=text")...)
		_, _, strictExit := runCoachCodesignalBaselineRaw(repo, append(base, "--format=text", "--fail-on-incomplete-coverage")...)
		stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, append(base, "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil())
		return reading{report, defaultExit, strictExit, unenteredGapAllClear.Match(text),
			countProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")}
	}
	bypassFinding := func(report *codesignal.Report) bool {
		return projectChangeRuleIDs(report.ProjectChanges)["architecture.layer_bypass"]
	}

	flipBody := func(fixture unenteredGapFixture) {
		read := scan(fixture.source, nil)

		Expect(read.unresolvedHandlerGaps).To(Equal(1), "one gap for the one registration: %+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(read.allClear).To(BeFalse())
		Expect(read.defaultExit).To(Equal(0), "the default exit code is unchanged")
		Expect(read.strictExit).To(Equal(3))
		Expect(bypassFinding(read.report)).To(BeFalse(), "this change adds no following: the handler stays unread")
	}
	flipArgs := []any{flipBody}
	for _, fixture := range unenteredGapUnderGapped() {
		flipArgs = append(flipArgs, Entry(fixture.name, fixture))
	}
	DescribeTable("reads incomplete, with the gap, and exits 3 under --fail-on-incomplete-coverage", flipArgs...)

	Describe("leaves the readings main already gives as they are", func() {
		It("an inline arrow function on a registration: the gap, incomplete, strict exit 3", func() {
			read := scan(unenteredGapHead+"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\napp.get(\"/u\", async (req: unknown, res: unknown) => {\n"+unenteredGapSink+"});\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(1))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.strictExit).To(Equal(3))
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
				Expect(read.strictExit).To(Equal(3))
				Expect(bypassFinding(read.report)).To(BeTrue(), "the handler after the middleware is still read")
			},
			Entry("app.get(path, cors(), h)", "app.get(\"/x\", cors(), h);\n"),
			Entry("app.get(path, helmet(), cors(), h)", "app.get(\"/x\", helmet(), cors(), h);\n"),
		)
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

		It("a string-typed first argument of a method that is not a registration method", func() {
			read := scan(unenteredGapHead+"declare const store: { has(key: string, fallback: unknown): boolean };\nconst key: string = String(process.argv[2]);\nconsole.log(store.has(key, 1));\n", nil)

			Expect(read.unresolvedHandlerGaps).To(Equal(0))
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		})
	})
})
