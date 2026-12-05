package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const coveredImportPrelude = "import { PrismaClient } from \"@prisma/client\";\nconst prisma = new PrismaClient();\n" +
	"interface App {\n  get(path: string, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n"

// coveredImportUsersModule is the module behind the import(): its f calls the data layer, so a handler that reaches it holds a
// bypass the search did not read.
const coveredImportUsersModule = "import { PrismaClient } from \"@prisma/client\";\nconst prisma = new PrismaClient();\n" +
	"export async function f(): Promise<unknown> {\n  return prisma.user.findMany();\n}\n"

const coveredImportHolderModule = "export const lazy = import(\"../util/users\");\nexport class K { static lazy = import(\"../util/users\"); }\n"

// coveredImportHandlerFile is a named handler h, after moduleLines, whose body is body, registered on /x.
func coveredImportHandlerFile(moduleLines, body string) string {
	return coveredImportPrelude + moduleLines +
		"async function h(req: unknown, res: unknown): Promise<void> {\n" + body + "  console.log(req, res);\n}\n" +
		"app.get(\"/x\", h);\n"
}

var coveredImportShapes = []struct {
	name, moduleLines, body string
	holder                  bool
}{
	{"a let assigned an import() after its declaration (L1)", "let lazy: any;\nlazy = import(\"../util/users\");\n", "  (await lazy).f();\n", false},
	{"a let typed as a promise and assigned an import() (L2)", "let lazy: Promise<any>;\nlazy = import(\"../util/users\");\n", "  const m = await lazy;\n  m.f();\n", false},
	{"an element access on an import() awaited in the handler (E1)", "", "  const m = await import(\"../util/users\");\n  m[\"f\"]();\n", false},
	{"an element access through a promise const (E2)", "const lazy = import(\"../util/users\");\n", "  (await lazy)[\"f\"]();\n", false},
	{"an imported holder (I1), whose module holds two import() calls, so two gaps", "import { lazy } from \"./lazy\";\n", "  (await lazy).f();\n", true},
	{"a namespace-imported holder (N1), whose module holds two import() calls, so two gaps", "import * as L from \"./lazy\";\n", "  (await L.lazy).f();\n", true},
	{"a class static holder (K1)", "class C { static lazy = import(\"../util/users\"); }\n", "  (await C.lazy).f();\n", false},
	{"an imported class static holder (K2), whose module holds two import() calls, so two gaps", "import { K } from \"./lazy\";\n", "  (await K.lazy).f();\n", true},
	{"a cast of the awaited import() (C1)", "const lazy = import(\"../util/users\");\n", "  ((await lazy) as { f(): void }).f();\n", false},
	{"a const holding an import(), awaited into a variable (C0)", "const lazy = import(\"../util/users\");\n", "  const m = await lazy;\n  m.f();\n", false},
}

// importCallsIn is how many import( calls the fixture's handler files hold: lazy.ts holds two, one per holder.
func importCallsIn(files map[string]string) int {
	return strings.Count(files["pkg/handlers/h.ts"]+files["pkg/handlers/lazy.ts"], "import(")
}

func coveredImportShapeEntries() []TableEntry {
	var rows []TableEntry
	for _, shape := range coveredImportShapes {
		rows = append(rows, coveredImportShapeEntry(shape.name, shape.moduleLines, shape.body, shape.holder, true),
			coveredImportShapeEntry(shape.name, shape.moduleLines, shape.body, shape.holder, false))
	}
	return rows
}

func coveredImportShapeEntry(name, moduleLines, body string, holder, moduleIsReal bool) TableEntry {
	files := map[string]string{"pkg/handlers/h.ts": coveredImportHandlerFile(moduleLines, body)}
	if holder {
		files["pkg/handlers/lazy.ts"] = coveredImportHolderModule
	}
	variant := ", the imported module absent"
	if moduleIsReal {
		files["pkg/util/users.ts"] = coveredImportUsersModule
		variant = ", the imported module present"
	}
	return Entry(name+variant, files, importCallsIn(files))
}

var _ = Describe("coach codesignal --project-language typescript reads a handler's search as incomplete when the code searched for it holds a dynamic import (#1255)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(files map[string]string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		for name, source := range files {
			commitFile(repo, name, source)
		}
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	dynamicImportGap := func(report *codesignal.Report) bool {
		return report.ProjectCoverage != nil && containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")
	}

	expectIncomplete := func(report *codesignal.Report, exitCode, importCalls int) {
		GinkgoHelper()
		Expect(report.ProjectCoverage).NotTo(BeNil())
		Expect(countProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(Equal(importCalls), "one gap per import() in the searched code: %+v", report.ProjectCoverage.Diagnostics)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(exitCode).To(Equal(3))
	}

	expectAsOnMain := func(report *codesignal.Report, exitCode int, wantBypass string) {
		GinkgoHelper()
		Expect(dynamicImportGap(report)).To(BeFalse(), "%+v", report.ProjectCoverage)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal(wantBypass))
		Expect(exitCode).To(Equal(0))
	}

	DescribeTable("records the dynamic-import gap for a named handler that calls through",
		func(files map[string]string, importCalls int) {
			report, exitCode := scan(files)

			expectIncomplete(report, exitCode, importCalls)
		},
		coveredImportShapeEntries(),
	)

	It("records the gap when the import() sits in a first-party module the handler's file imports, behind a function it calls", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("import { load } from \"../util/loader\";\n", "  await load();\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap when the import() sits two static imports away from the handler's file", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/util/facade.ts": "export { load } from \"./loader\";\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("import { load } from \"../util/facade\";\n", "  await load();\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap when the handler's file brings in the module holding the import() through import = require()", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("import loader = require(\"../util/loader\");\n", "  await loader.load();\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap when the import() sits in a package committed under vendor/ that the handler's file imports", func() {
		report, exitCode := scan(map[string]string{
			"vendor/lazy-pkg/package.json": `{"name":"lazy-pkg","version":"1.0.0","main":"index.ts","types":"index.ts"}`,
			"vendor/lazy-pkg/index.ts":     "export async function load(): Promise<unknown> {\n  return import(\"./inner\");\n}\n",
			"vendor/lazy-pkg/inner.ts":     "export const x = 1;\n",
			"pkg/handlers/h.ts":            coveredImportHandlerFile("import { load } from \"lazy-pkg\";\n", "  await load();\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap, and completes, when the modules the handler's file imports import each other", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/util/a.ts":     "import { b } from \"./b\";\nexport function a(): number {\n  return b();\n}\n",
			"pkg/util/b.ts":     "import { a } from \"./a\";\nexport function b(): number {\n  void import(\"./users\");\n  return 1 + Number(a === undefined);\n}\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { a } from \"../util/a\";\n", "  a();\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap when the import() sits in the file that registers a handler declared elsewhere", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts":     coveredImportUsersModule,
			"pkg/handlers/users.ts": "export async function h(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res);\n}\n",
			"pkg/handlers/routes.ts": coveredImportPrelude + "import { h } from \"./users\";\nconst lazy = import(\"../util/users\");\n" +
				"void lazy;\napp.get(\"/x\", h);\n",
		})

		expectIncomplete(report, exitCode, 1)
	})

	DescribeTable("records exactly one gap for an import() written in the handler, however the handler uses it",
		func(body string) {
			report, exitCode := scan(map[string]string{
				"pkg/util/users.ts": coveredImportUsersModule,
				"pkg/handlers/h.ts": coveredImportHandlerFile("", body),
			})

			expectIncomplete(report, exitCode, 1)
		},
		Entry("awaited into a variable and called through it (F1)", "  const m = await import(\"../util/users\");\n  await m.f();\n"),
		Entry("destructured from the awaited import() (F2)", "  const { f } = await import(\"../util/users\");\n  await f();\n"),
		Entry("called through .then (F3)", "  await import(\"../util/users\").then((m) => m.f());\n"),
	)

	It("records the gap when the import() sits in a module two plain imports away that the handler does not use (T1)", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/handlers/a.ts": "import { b } from \"./b\";\nexport const a = b;\n",
			"pkg/handlers/b.ts": "export const lazy = import(\"../util/users\");\nexport const b = 1;\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { a } from \"./a\";\n", "  console.log(a);\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap when a value the handler logs comes from a module that also holds an import() (T3)", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/util/g.ts":     "export const g = 1;\nexport const later = import(\"./users\");\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"../util/g\";\n", "  console.log(g);\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("keeps the bypass finding of a handler that calls the data layer directly and also holds an import() (T5)", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/handlers/h.ts": coveredImportHandlerFile("", "  await prisma.user.findMany();\n  await import(\"../util/users\");\n"),
		})

		Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap for a handler declared in a global script whose own file holds the import(), which the registering file does not import (V11)", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/handlers/global.ts": "let lazyG: any;\nlazyG = import(\"../util/users\");\n" +
				"async function getUsersGlobal(req: unknown, res: unknown): Promise<void> {\n  await (await lazyG).f();\n  console.log(req, res);\n}\n",
			"pkg/handlers/users.ts": coveredImportPrelude + "app.get(\"/x\", getUsersGlobal);\n",
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap for a handler declared in a clean global script when the registering file holds the import()", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts":      coveredImportUsersModule,
			"pkg/handlers/global.ts": "async function getUsersGlobal(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res);\n}\n",
			"pkg/handlers/users.ts":  coveredImportPrelude + "const lazy = import(\"../util/users\");\nvoid lazy;\napp.get(\"/x\", getUsersGlobal);\n",
		})

		expectIncomplete(report, exitCode, 1)
	})

	DescribeTable("records exactly one gap for one handler registered from two files, one of which holds the import() (G12)",
		func(withImport, withoutImport string) {
			report, exitCode := scan(map[string]string{
				"pkg/util/users.ts": coveredImportUsersModule,
				"pkg/handlers/h.ts": "export async function h(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res);\n}\n",
				withoutImport:       coveredImportPrelude + "import { h } from \"./h\";\napp.get(\"/x\", h);\n",
				withImport:          coveredImportPrelude + "import { h } from \"./h\";\nconst lazy = import(\"../util/users\");\nvoid lazy;\napp.get(\"/y\", h);\n",
			})

			expectIncomplete(report, exitCode, 1)
		},
		Entry("the file without the import() registering first", "pkg/handlers/r2.ts", "pkg/handlers/r1.ts"),
		Entry("the file with the import() registering first", "pkg/handlers/a_r1.ts", "pkg/handlers/b_r2.ts"),
	)

	It("records the gap when the handler's file imports the module holding the import() through a tsconfig paths alias (F4)", func() {
		report, exitCode := scan(map[string]string{
			"tsconfig.json":     `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","baseUrl":".","paths":{"@app/*":["pkg/util/*"]}}}`,
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/util/g.ts":     "export const g = 1;\nexport const later = import(\"./users\");\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { g } from \"@app/g\";\n", "  console.log(g);\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	It("records the gap when the handler's file loads the module holding the import() through a literal require() (F2)", func() {
		report, exitCode := scan(map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("declare function require(id: string): any;\nconst loader = require(\"../util/loader\");\n", "  await loader.load();\n"),
		})

		expectIncomplete(report, exitCode, 1)
	})

	DescribeTable("records one gap per import(), not one per handler that reaches it, and counts neither handler's registration as searched",
		func(files map[string]string) {
			report, exitCode := scan(files)

			expectIncomplete(report, exitCode, 1)
			Expect(report.ProjectCoverage.Counts).To(HaveKeyWithValue("route_registrations", 2), "%+v", report.ProjectCoverage.Counts)
			Expect(report.ProjectCoverage.Counts["route_registrations_searched"]).To(Equal(0), "%+v", report.ProjectCoverage.Counts)
		},
		Entry("a helper module with one import() imported by two registering files (G4)", map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/a.ts":  coveredImportPrelude + "import { load } from \"../util/loader\";\nasync function ha(req: unknown, res: unknown): Promise<void> {\n  await load();\n  console.log(req, res);\n}\napp.get(\"/a\", ha);\n",
			"pkg/handlers/b.ts":  coveredImportPrelude + "import { load } from \"../util/loader\";\nasync function hb(req: unknown, res: unknown): Promise<void> {\n  await load();\n  console.log(req, res);\n}\napp.get(\"/b\", hb);\n",
		}),
		Entry("two handlers registered in one file that holds one import() (G5)", map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/handlers/h.ts": coveredImportPrelude + "const lazy = import(\"../util/users\");\nvoid lazy;\n" +
				"async function ha(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res);\n}\n" +
				"async function hb(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res);\n}\n" +
				"app.get(\"/a\", ha);\napp.get(\"/b\", hb);\n",
		}),
	)

	DescribeTable("keeps saying a handler resolved through a dynamic import was not searched, whatever handler the search entered before or after it",
		func(registrations string, wantFinding bool) {
			report, exitCode := scan(map[string]string{
				"pkg/util/users.ts": coveredImportUsersModule,
				"pkg/handlers/users.ts": coveredImportPrelude + "declare function lazy(load: () => Promise<unknown>): unknown;\n" +
					"async function ok(req: unknown, res: unknown): Promise<void> {\n  console.log(req, res);\n}\n" +
					"async function getUsers(req: unknown, res: unknown): Promise<void> {\n  await prisma.user.findMany();\n  console.log(req, res);\n}\n" +
					registrations,
			})

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(unenteredDynamicHandlerGap(report.ProjectCoverage.Diagnostics)).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(projectChangeRuleIDs(report.ProjectChanges)["architecture.layer_bypass"]).To(Equal(wantFinding), "%+v", report.ProjectChanges)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(3))
		},
		Entry("a searched handler before it in one registration (W1)", "app.get(\"/users\", ok, lazy(() => import(\"../util/users\")));\n", false),
		Entry("a searched handler after it in one registration", "app.get(\"/users\", lazy(() => import(\"../util/users\")), ok);\n", false),
		Entry("a searched handler registered before it (W3)", "app.get(\"/a\", ok);\napp.get(\"/b\", lazy(() => import(\"../util/users\")));\n", false),
		Entry("a searched handler registered after it", "app.get(\"/b\", lazy(() => import(\"../util/users\")));\napp.get(\"/a\", ok);\n", false),
		Entry("a handler with a direct bypass registered before it (W6)", "app.get(\"/a\", getUsers);\napp.get(\"/b\", lazy(() => import(\"../util/users\")));\n", true),
	)

	DescribeTable("leaves a handler whose searched code holds no import() call as it reads on main",
		func(files map[string]string, wantBypass string) {
			report, exitCode := scan(files)

			expectAsOnMain(report, exitCode, wantBypass)
		},
		Entry("built-ins only (X0)", map[string]string{"pkg/handlers/h.ts": coveredImportHandlerFile("",
			"  const s = JSON.stringify({ n: Math.max(1, 2), d: new Date().toISOString() });\n  await Promise.all([Promise.resolve(s)]);\n  setTimeout(() => console.log(s), 0);\n")}, "complete"),
		Entry("a local function with a body (X1)", map[string]string{"pkg/handlers/h.ts": coveredImportHandlerFile("function helper(): number {\n  return 1;\n}\n", "  helper();\n")}, "bounded"),
		Entry("an import() in a client-side lazy() in a file that registers no route and that no handler's file imports (X2)", map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/web/page.ts":   "declare function lazy(load: () => Promise<unknown>): unknown;\nexport const Page = lazy(() => import(\"../util/users\"));\n",
			"pkg/handlers/h.ts": coveredImportHandlerFile("", ""),
		}, "complete"),
		Entry("an import() type in a type position (X3)", map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/handlers/h.ts": coveredImportHandlerFile("type U = typeof import(\"../util/users\");\nlet u: U | undefined;\n", "  console.log(u);\n"),
		}, "complete"),
		Entry("import( only in a string and a comment (X4)", map[string]string{"pkg/handlers/h.ts": coveredImportHandlerFile("// import(\"../util/users\")\nconst text = 'import(\"../util/users\")';\n", "  console.log(text);\n")}, "complete"),
		Entry("a static import of the module, with no import() (X5)", map[string]string{
			"pkg/util/users.ts": coveredImportUsersModule,
			"pkg/handlers/h.ts": coveredImportHandlerFile("import { f } from \"../util/users\";\n", "  console.log(f);\n"),
		}, "complete"),
		Entry("a require() whose specifier is not a literal, of a module holding an import()", map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("declare function require(id: string): any;\nconst where = \"../util/loader\";\nconst loader = require(where);\n", "  await loader.load();\n"),
		}, "complete"),
		Entry("a function other than require() called with the literal path of a module holding an import()", map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("declare function fetchText(url: string): string;\nconst page = fetchText(\"../util/loader\");\n", "  console.log(page);\n"),
		}, "complete"),
		Entry("a require() with a second argument after the literal path of a module holding an import()", map[string]string{
			"pkg/util/users.ts":  coveredImportUsersModule,
			"pkg/util/loader.ts": "export async function load(): Promise<unknown> {\n  return (await import(\"./users\")).f();\n}\n",
			"pkg/handlers/h.ts":  coveredImportHandlerFile("declare function require(id: string, options?: unknown): any;\nconst loader = require(\"../util/loader\", {});\n", "  console.log(loader);\n"),
		}, "complete"),
		Entry("an import() in a file nothing imports (T4)", map[string]string{
			"pkg/util/users.ts":      coveredImportUsersModule,
			"pkg/handlers/orphan.ts": "export const lazy = import(\"../util/users\");\n",
			"pkg/handlers/h.ts":      coveredImportHandlerFile("", ""),
		}, "complete"),
	)
})

// unenteredDynamicHandlerGap is whether diagnostics say a route handler resolved through a dynamic import was never entered,
// the statement the first screen counts as a handler that was not searched.
func unenteredDynamicHandlerGap(diagnostics []projectmodel.Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Code == "ts_reachability_dynamic_import_gap" && strings.HasPrefix(d.Message, "route handler is resolved through a dynamic import") {
			return true
		}
	}
	return false
}
