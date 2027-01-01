package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// importHolderShape is one way a handler can reach an import() promise that the walk cannot trace to a declaration inside the
// handler: imports go first in the file that holds the handler, moduleLevel follows them, body runs in the handler, and files
// are further project files the shape needs.
type importHolderShape struct {
	name, imports, moduleLevel, body string
	files                            map[string]string
}

const (
	holderModulePath  = "pkg/handlers/holder.ts"
	holderModuleLazy  = "export const lazy = import(\"../util/users\");\n"
	holderCallThrough = "  await (await lazy).allUsers();\n"
)

// importHolderForm writes a handler of one form around a shape: registered inline (a), held in a const (b), or declared in a
// file of its own and imported where it is registered (c).
type importHolderForm struct {
	name  string
	write func(shape importHolderShape) map[string]string
}

func handlerBody(shape importHolderShape) string {
	return "{\n" + shape.body + "  console.log(req, res);\n}"
}

func withShapeFiles(shape importHolderShape, files map[string]string) map[string]string {
	for path, source := range shape.files {
		files[path] = source
	}
	return files
}

var importHolderForms = []importHolderForm{
	{"an inline handler", func(shape importHolderShape) map[string]string {
		app := shape.imports + awaitedImportAppHead + shape.moduleLevel + "\napp.get(\"/lazy\", async (req, res) => " + handlerBody(shape) + ");\n"
		return withShapeFiles(shape, map[string]string{"pkg/handlers/lazy.ts": app})
	}},
	{"a handler held in a const", func(shape importHolderShape) map[string]string {
		app := shape.imports + awaitedImportAppHead + shape.moduleLevel +
			"\nconst lazyUsers = async (req: unknown, res: unknown) => " + handlerBody(shape) + ";\napp.get(\"/lazy\", lazyUsers);\n"
		return withShapeFiles(shape, map[string]string{"pkg/handlers/lazy.ts": app})
	}},
	{"a handler imported from another project file", func(shape importHolderShape) map[string]string {
		impl := shape.imports + shape.moduleLevel + "\nexport const lazyUsers = async (req: unknown, res: unknown): Promise<void> => " + handlerBody(shape) + ";\n"
		app := "import { lazyUsers } from \"./impl\";\n" + awaitedImportAppHead + "app.get(\"/lazy\", lazyUsers);\n"
		return withShapeFiles(shape, map[string]string{"pkg/handlers/impl.ts": impl, "pkg/handlers/lazy.ts": app})
	}},
}

var untraceableImportHolders = []importHolderShape{
	{
		name: "a let assigned after its declaration",
		body: "  let lazy;\n  lazy = import(\"../util/users\");\n" + holderCallThrough,
	},
	{
		name:        "an element access on the awaited module",
		moduleLevel: awaitedImportPromise,
		body:        "  const m = await lazy;\n  await m[\"allUsers\"]();\n",
	},
	{
		name:    "a holder imported from another project file",
		imports: "import { lazy } from \"./holder\";\n",
		body:    holderCallThrough,
		files:   map[string]string{holderModulePath: holderModuleLazy},
	},
	{
		name:    "a holder reached through a namespace import",
		imports: "import * as L from \"./holder\";\n",
		body:    "  await (await L.lazy).allUsers();\n",
		files:   map[string]string{holderModulePath: holderModuleLazy},
	},
	{
		name:        "a static member of a class",
		moduleLevel: "class Loader {\n  static lazy = import(\"../util/users\");\n}\n",
		body:        "  await (await Loader.lazy).allUsers();\n",
	},
	{
		name:        "a type assertion on the awaited module",
		moduleLevel: awaitedImportPromise,
		body:        "  await ((await lazy) as { allUsers(): Promise<void> }).allUsers();\n",
	},
}

var _ = Describe("coach codesignal --project-language typescript does not read a handler as clean when an import() reaches it through a holder the walk cannot trace", Label("ts-project-backend"), func() {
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
		commitFile(repo, "pkg/util/users.ts", awaitedImportUsersModule)
		for name, source := range files {
			commitFile(repo, name, source)
		}
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	entries := func(shapes []importHolderShape) []TableEntry {
		var rows []TableEntry
		for _, shape := range shapes {
			for _, form := range importHolderForms {
				rows = append(rows, Entry(form.name+" that calls through "+shape.name, form.write(shape)))
			}
		}
		return rows
	}

	DescribeTable("records a dynamic-import gap, reports the bypass search incomplete, and exits 3 under --fail-on-incomplete-coverage",
		func(files map[string]string) {
			report, exitCode := scan(files)

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(3))
		},
		entries(untraceableImportHolders),
	)

	DescribeTable("leaves ordinary calls alone: no dynamic-import gap, a search that finishes, exit 0",
		func(files map[string]string) {
			report, exitCode := scan(files)

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("bounded"))
			Expect(exitCode).To(Equal(0))
		},
		entries([]importHolderShape{{
			name: "values declared in the handler and built-ins",
			body: "  const local = { run(): void {} };\n  local.run();\n  local[\"run\"]();\n  console.log([1].map((n) => n + 1), JSON.stringify(local));\n",
		}}),
	)
})
