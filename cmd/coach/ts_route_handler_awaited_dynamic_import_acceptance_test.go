package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const awaitedImportAppHead = "interface Handler {\n  (req: unknown, res: unknown): void | Promise<void>;\n}\n" +
	"interface App {\n  get(path: string, ...handlers: Handler[]): void;\n}\n" +
	"declare const app: App;\n\n"

// awaitedImportUsersModule is the module the handler loads lazily. It calls the data layer, so a handler that reaches it
// through the dynamic import holds a bypass the search did not read.
const awaitedImportUsersModule = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n" +
	"export async function allUsers(): Promise<unknown> {\n  return prisma.user.findMany();\n}\n"

// awaitedImportHandler registers a handler whose body is body, after the module-level declarations, inline or as a named
// function declaration.
func awaitedImportHandler(moduleLevel, body string, inline bool) string {
	if inline {
		return awaitedImportAppHead + moduleLevel + "\napp.get(\"/lazy\", async (req, res) => {\n" + body + "  console.log(req, res);\n});\n"
	}
	return awaitedImportAppHead + moduleLevel +
		"\nexport async function lazyUsers(req: unknown, res: unknown): Promise<void> {\n" + body + "  console.log(req, res);\n}\n" +
		"app.get(\"/lazy\", lazyUsers);\n"
}

const awaitedImportPromise = "const lazy = import(\"../util/users\");\n"

var _ = Describe("coach codesignal --project-language typescript does not read a handler as clean when it calls through an awaited dynamic import", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(handlerSource string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "pkg/util/users.ts", awaitedImportUsersModule)
		commitFile(repo, "pkg/handlers/lazy.ts", handlerSource)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	shapes := []struct {
		name, moduleLevel, body string
	}{
		{"awaits a module-level import() promise into a variable and calls through it", awaitedImportPromise, "  const m = await lazy;\n  await m.allUsers();\n"},
		{"calls through a parenthesised await of a module-level import() promise", awaitedImportPromise, "  await (await lazy).allUsers();\n"},
		{"awaits a variable that holds a module-level import() promise", awaitedImportPromise, "  const pending = lazy;\n  const m = await pending;\n  await m.allUsers();\n"},
		{"calls a function destructured from a module-level awaited import()", "const { allUsers } = await import(\"../util/users\");\n", "  await allUsers();\n"},
		{"calls through .then on a module-level import() promise", awaitedImportPromise, "  await lazy.then((m) => m.allUsers());\n"},
		{"awaits a function that returns import() and calls through the result", "const load = () => import(\"../util/users\");\n", "  const m = await load();\n  await m.allUsers();\n"},
	}
	entries := func() []TableEntry {
		var rows []TableEntry
		for _, shape := range shapes {
			rows = append(rows,
				Entry("an inline handler that "+shape.name, awaitedImportHandler(shape.moduleLevel, shape.body, true)),
				Entry("a named handler that "+shape.name, awaitedImportHandler(shape.moduleLevel, shape.body, false)))
		}
		return rows
	}

	DescribeTable("records a dynamic-import gap, reports the bypass search incomplete, and exits 3 under --fail-on-incomplete-coverage",
		func(handlerSource string) {
			report, exitCode := scan(handlerSource)

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(3))
		},
		entries(),
	)

	It("records one dynamic-import gap for an import() in a handler and a call through it on a later line", func() {
		report, _ := scan(awaitedImportHandler("", "  const m = await import(\"../util/users\");\n  await m.allUsers();\n", false))

		Expect(report.ProjectCoverage).NotTo(BeNil())
		Expect(countProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(Equal(1), "%+v", report.ProjectCoverage.Diagnostics)
	})

	It("stops on variables initialised from each other, and completes the search", func() {
		report, exitCode := scan(awaitedImportHandler("const first: any = second;\nconst second: any = first;\n", "  first.run();\n", true))

		Expect(report.ProjectCoverage).NotTo(BeNil())
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(BeFalse(), "%+v", report.ProjectCoverage)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
		Expect(exitCode).To(Equal(0))
	})
})
