package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const boundHandlerAppHead = "type Handler = (req: unknown, res: unknown) => void | Promise<void>;\n" +
	"interface App {\n  get(path: string, ...handlers: Handler[]): void;\n}\n" +
	"declare const app: App;\n\n" +
	"function auth(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"

const boundHandlerPrisma = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n"

// boundHandlerBody is a handler body that calls the data layer directly, or only logs.
func boundHandlerBody(callsDataLayer bool) string {
	if callsDataLayer {
		return "{\n  await prisma.user.findMany();\n  console.log(req, res);\n}"
	}
	return "{\n  console.log(req, res);\n}"
}

// boundHandlerForm writes one way of naming a handler: the files it needs, with the handler named listUsers wherever the app
// file registers it.
type boundHandlerForm func(callsDataLayer bool) map[string]string

func appRegistering(imports, declarations string, afterMiddleware bool) string {
	handlers := "listUsers"
	if afterMiddleware {
		handlers = "auth, listUsers"
	}
	return imports + boundHandlerAppHead + declarations + "\napp.get(\"/users\", " + handlers + ");\n"
}

func boundInApp(declaration func(body string) string) func(afterMiddleware bool) boundHandlerForm {
	return func(afterMiddleware bool) boundHandlerForm {
		return func(callsDataLayer bool) map[string]string {
			return map[string]string{"pkg/handlers/app.ts": appRegistering(boundHandlerPrisma, declaration(boundHandlerBody(callsDataLayer)), afterMiddleware)}
		}
	}
}

func importedFrom(module func(body string) map[string]string, importLine string) func(afterMiddleware bool) boundHandlerForm {
	return func(afterMiddleware bool) boundHandlerForm {
		return func(callsDataLayer bool) map[string]string {
			files := module(boundHandlerBody(callsDataLayer))
			files["pkg/handlers/app.ts"] = appRegistering(importLine+"\n", "", afterMiddleware)
			return files
		}
	}
}

var (
	constArrow = boundInApp(func(body string) string {
		return "const listUsers = async (req: unknown, res: unknown) => " + body + ";\n"
	})
	constFunctionExpr = boundInApp(func(body string) string {
		return "const listUsers = async function (req: unknown, res: unknown) " + body + ";\n"
	})
	unwrittenLetArrow = boundInApp(func(body string) string {
		return "let listUsers = async (req: unknown, res: unknown) => " + body + ";\n"
	})
	importedDeclaration   = importedFrom(declarationModule("export async function listUsers"), `import { listUsers } from "./users";`)
	importedConstArrow    = importedFrom(constArrowModule, `import { listUsers } from "./users";`)
	reExportedDeclaration = importedFrom(reExportingModule, `import { listUsers } from "./index";`)
	defaultImported       = importedFrom(declarationModule("export default async function listUsers"), `import listUsers from "./users";`)
)

func declarationModule(signature string) func(body string) map[string]string {
	return func(body string) map[string]string {
		return map[string]string{"pkg/handlers/users.ts": boundHandlerPrisma + signature + "(req: unknown, res: unknown) " + body + "\n"}
	}
}

func constArrowModule(body string) map[string]string {
	return map[string]string{"pkg/handlers/users.ts": boundHandlerPrisma + "export const listUsers = async (req: unknown, res: unknown) => " + body + ";\n"}
}

func reExportingModule(body string) map[string]string {
	files := declarationModule("export async function listUsers")(body)
	files["pkg/handlers/index.ts"] = "export { listUsers } from \"./users\";\n"
	return files
}

var _ = Describe("coach codesignal --project-language typescript enters a handler held in a const or unwritten let, or imported from the project (#1162)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(policy string, files map[string]string) (*codesignal.Report, int) {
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
		commitFile(repo, "project.json", policy)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	unresolvedHandlerGap := func(report *codesignal.Report) bool {
		return report.ProjectCoverage != nil && containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")
	}

	forms := []struct {
		name string
		form func(afterMiddleware bool) boundHandlerForm
	}{
		{"a const async arrow", constArrow},
		{"a const function expression", constFunctionExpr},
		{"a let arrow nothing writes", unwrittenLetArrow},
		{"an imported function declaration", importedDeclaration},
		{"an imported const arrow", importedConstArrow},
		{"a function declaration imported through a re-export", reExportedDeclaration},
		{"a default-imported function declaration", defaultImported},
	}
	entries := func() []TableEntry {
		var rows []TableEntry
		for _, form := range forms {
			rows = append(rows, Entry(form.name, form.form, false), Entry(form.name+" after middleware", form.form, true))
		}
		return rows
	}

	DescribeTable("reports the handler's direct call to the data layer as a bypass, and raises no unresolved-handler gap",
		func(form func(bool) boundHandlerForm, afterMiddleware bool) {
			report, _ := scan(tsLayerBypassRequiredConfigJSON, form(afterMiddleware)(true))

			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
			Expect(unresolvedHandlerGap(report)).To(BeFalse(), "%+v", report.ProjectCoverage)
		},
		entries(),
	)

	DescribeTable("finds no bypass in such a handler that calls no data layer, completes the search, and exits 0 under --fail-on-incomplete-coverage",
		func(form func(bool) boundHandlerForm, afterMiddleware bool) {
			report, exitCode := scan(tsLayerBypassRequiredConfigJSON, form(afterMiddleware)(false))

			Expect(projectChangeRuleIDs(report.ProjectChanges)).NotTo(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
			Expect(unresolvedHandlerGap(report)).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(exitCode).To(Equal(0))
		},
		entries(),
	)

	DescribeTable("searches each of two handlers whose names would collide in one file, and reports the one that calls the data layer",
		func(source string) {
			report, _ := scan(tsLayerBypassRequiredConfigJSON, map[string]string{"pkg/handlers/app.ts": source})

			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
		},
		Entry("two const handlers named alike in two functions", boundHandlerPrisma+boundHandlerAppHead+
			"function a(): void {\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(false)+";\n  app.get(\"/a\", list);\n}\n"+
			"function b(): void {\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(true)+";\n  app.get(\"/b\", list);\n}\n"),
		Entry("two const handlers named alike in two functions, the first calling the data layer", boundHandlerPrisma+boundHandlerAppHead+
			"function a(): void {\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(true)+";\n  app.get(\"/a\", list);\n}\n"+
			"function b(): void {\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(false)+";\n  app.get(\"/b\", list);\n}\n"),
		Entry("a module-level const and a nested const named alike", boundHandlerPrisma+boundHandlerAppHead+
			"const list = async (req: unknown, res: unknown) => "+boundHandlerBody(false)+";\napp.get(\"/a\", list);\n"+
			"function b(): void {\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(true)+";\n  app.get(\"/b\", list);\n}\n"),
		Entry("a module-level const and a block-scoped const named alike", boundHandlerPrisma+boundHandlerAppHead+
			"const list = async (req: unknown, res: unknown) => "+boundHandlerBody(false)+";\napp.get(\"/a\", list);\n"+
			"{\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(true)+";\n  app.get(\"/b\", list);\n}\n"),
		Entry("a module-level function and a nested const named alike", boundHandlerPrisma+boundHandlerAppHead+
			"async function list(req: unknown, res: unknown) "+boundHandlerBody(false)+"\napp.get(\"/a\", list);\n"+
			"function b(): void {\n  const list = async (req: unknown, res: unknown) => "+boundHandlerBody(true)+";\n  app.get(\"/b\", list);\n}\n"),
		Entry("inline handlers whose numbered label equals a literal route", boundHandlerPrisma+boundHandlerAppHead+
			"app.get(\"/a\", async (req: unknown, res: unknown) => "+boundHandlerBody(false)+");\n"+
			"app.get(\"/a\", async (req: unknown, res: unknown) => "+boundHandlerBody(false)+");\n"+
			"app.get(\"/a (2)\", async (req: unknown, res: unknown) => "+boundHandlerBody(true)+");\n"),
		Entry("two function declarations named alike in two functions", boundHandlerPrisma+boundHandlerAppHead+
			"function a(): void {\n  async function list(req: unknown, res: unknown) "+boundHandlerBody(false)+"\n  app.get(\"/a\", list);\n}\n"+
			"function b(): void {\n  async function list(req: unknown, res: unknown) "+boundHandlerBody(true)+"\n  app.get(\"/b\", list);\n}\n"),
	)

	It("reports one bypass for one handler registered on two routes", func() {
		report, _ := scan(tsLayerBypassRequiredConfigJSON, map[string]string{"pkg/handlers/app.ts": boundHandlerPrisma + boundHandlerAppHead +
			"async function list(req: unknown, res: unknown) " + boundHandlerBody(true) + "\napp.get(\"/a\", list);\napp.get(\"/b\", list);\n"})

		Expect(layerBypassChanges(report.ProjectChanges)).To(HaveLen(1), "%+v", report.ProjectChanges)
	})

	It("reports one bypass for one handler imported into two files", func() {
		files := declarationModule("export async function listUsers")(boundHandlerBody(true))
		files["pkg/handlers/app.ts"] = appRegistering("import { listUsers } from \"./users\";\n", "", false)
		files["pkg/handlers/admin.ts"] = strings.Replace(appRegistering("import { listUsers } from \"./users\";\n", "", false), "\"/users\"", "\"/admin/users\"", 1)
		report, _ := scan(tsLayerBypassRequiredConfigJSON, files)

		Expect(layerBypassChanges(report.ProjectChanges)).To(HaveLen(1), "%+v", report.ProjectChanges)
	})

	It("names the second of two same-named handlers in a file by its ordinal", func() {
		report, _ := scan(tsLayerBypassRequiredConfigJSON, map[string]string{"pkg/handlers/app.ts": boundHandlerPrisma + boundHandlerAppHead +
			"function a(): void {\n  async function list(req: unknown, res: unknown) " + boundHandlerBody(false) + "\n  app.get(\"/a\", list);\n}\n" +
			"function b(): void {\n  async function list(req: unknown, res: unknown) " + boundHandlerBody(true) + "\n  app.get(\"/b\", list);\n}\n"})

		bypasses := layerBypassChanges(report.ProjectChanges)
		Expect(bypasses).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(fmt.Sprintf("%+v", bypasses[0])).To(ContainSubstring("file:pkg/handlers/app.ts#list (2)"))
	})

	DescribeTable("does not enter a handler that could be another function at the call, or that is not the project's own code, and reads the bypass search incomplete, exiting as --fail-on-incomplete-coverage says",
		func(policy string, files map[string]string, expectedExit int) {
			report, exitCode := scan(policy, files)

			Expect(unresolvedHandlerGap(report)).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(exitCode).To(Equal(expectedExit))
		},
		Entry("a let reassigned by assignment", tsLayerBypassRequiredConfigJSON, reassignedLet("listUsers = async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through a destructuring assignment", tsLayerBypassRequiredConfigJSON, reassignedLet("[listUsers] = [async (req: unknown, res: unknown) => {}];\n"), 0),
		Entry("a let reassigned by a logical assignment", tsLayerBypassRequiredConfigJSON, reassignedLet("listUsers ||= async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through an object destructuring assignment", tsLayerBypassRequiredConfigJSON, reassignedLet("({ listUsers } = { listUsers: async (req: unknown, res: unknown) => {} });\n"), 0),
		Entry("a let reassigned through an array destructuring for-of target", tsLayerBypassRequiredConfigJSON, reassignedLet("for ([listUsers] of [[async (req: unknown, res: unknown) => {}]]) {}\n"), 0),
		Entry("a let reassigned through an object destructuring for-of target", tsLayerBypassRequiredConfigJSON, reassignedLet("for ({ listUsers } of [{ listUsers: async (req: unknown, res: unknown) => {} }]) {}\n"), 0),
		Entry("a let reassigned through parentheses", tsLayerBypassRequiredConfigJSON, reassignedLet("(listUsers) = async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through an as expression", tsLayerBypassRequiredConfigJSON, reassignedLet("(listUsers as unknown) = async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through a satisfies expression", tsLayerBypassRequiredConfigJSON, reassignedLet("(listUsers satisfies unknown) = async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through a type assertion", tsLayerBypassRequiredConfigJSON, reassignedLet("(<unknown>listUsers) = async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through a non-null assertion", tsLayerBypassRequiredConfigJSON, reassignedLet("listUsers! = async (req: unknown, res: unknown) => {};\n"), 0),
		Entry("a let reassigned through a renamed for-of destructuring target", tsLayerBypassRequiredConfigJSON, reassignedLet("for ({ k: listUsers } of [{ k: async (req: unknown, res: unknown) => {} }]) {}\n"), 0),
		Entry("a let reassigned as a for-in variable", tsLayerBypassRequiredConfigJSON, reassignedLet("for (listUsers in { a: 1 }) {}\n"), 0),
		Entry("a let reassigned through a default-valued shorthand destructuring assignment", tsLayerBypassRequiredConfigJSON, reassignedLet("({ listUsers = async (req: unknown, res: unknown) => {} } = {});\n"), 0),
		Entry("a member of a default-imported object", tsLayerBypassRequiredConfigJSON, map[string]string{
			"pkg/handlers/users.ts": boundHandlerPrisma + "export default {\n  listUsers: async (req: unknown, res: unknown) => " + boundHandlerBody(true) + ",\n};\n",
			"pkg/handlers/app.ts":   "import handlers from \"./users\";\n" + boundHandlerAppHead + "\napp.get(\"/users\", handlers.listUsers);\n",
		}, 0),
		Entry("a function imported from a package", tsLayerBypassRequiredConfigJSON, map[string]string{
			"node_modules/handlers-pkg/package.json": `{"name":"handlers-pkg","types":"index.ts","main":"index.ts"}`,
			"node_modules/handlers-pkg/index.ts":     "export async function listUsers(req: unknown, res: unknown) " + boundHandlerBody(false) + "\n",
			"pkg/handlers/app.ts":                    appRegistering("import { listUsers } from \"handlers-pkg\";\n", "", false),
		}, 3),
		Entry("a function imported from outside the policy's roots", strings.Replace(tsLayerBypassRequiredConfigJSON, `"roots":["."]`, `"roots":["pkg"]`, 1), map[string]string{
			"pkg/tsconfig.json":   tsProjectTSConfigJSON,
			"lib/users.ts":        boundHandlerPrisma + "export async function listUsers(req: unknown, res: unknown) " + boundHandlerBody(true) + "\n",
			"pkg/handlers/app.ts": appRegistering("import { listUsers } from \"../../lib/users\";\n", "", false),
		}, 3),
	)
})

// reassignedLet holds the handler in a let and then writes it again with write, so at the call it may be another function.
func reassignedLet(write string) map[string]string {
	return map[string]string{"pkg/handlers/app.ts": appRegistering(boundHandlerPrisma, "let listUsers = async (req: unknown, res: unknown) => "+boundHandlerBody(true)+";\n"+write, false)}
}

func layerBypassChanges(changes []codesignal.ProjectChange) []codesignal.ProjectChange {
	var bypasses []codesignal.ProjectChange
	for _, change := range changes {
		if change.RuleID == "architecture.layer_bypass" {
			bypasses = append(bypasses, change)
		}
	}
	return bypasses
}
