package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// tsInlineRouteHandlerPrelude declares the two registration receivers the
// fixtures below use, so every shape type-checks against real TypeScript.
const tsInlineRouteHandlerPrelude = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface Handler {\n  (req: unknown, res: unknown): void | Promise<void>;\n}\ninterface App {\n  get(path: string, handler: Handler): void;\n}\ninterface Router {\n  post(path: string, handler: Handler): void;\n}\ndeclare const app: App;\ndeclare const router: Router;\n"

const tsInlineArrowHandlerBypass = tsInlineRouteHandlerPrelude + "\napp.get(\"/users\", async (req, res) => {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

const tsInlineFunctionExpressionHandlerBypass = tsInlineRouteHandlerPrelude + "\nrouter.post(\"/users\", function (req, res) {\n  const users = prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

const tsInlineHandlerCallingHelper = tsInlineRouteHandlerPrelude + "\nfunction loadUsers(): Promise<unknown[]> {\n  return prisma.user.findMany();\n}\n\napp.get(\"/users\", async (req, res) => {\n  const users = await loadUsers();\n  console.log(users, req, res);\n});\n"

var _ = Describe("coach codesignal --project-language typescript searches an inline route handler like a named one (issue #1162)", func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(handlerSource string) *codesignal.Report {
		repo := newTempGitRepo()
		version := realTypescriptVersion()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(version))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "pkg/handlers/inline.ts", handlerSource)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		return decodeCoachReport(stdout)
	}

	When("a handler registered as an inline function calls the data layer directly in its own body", func() {
		DescribeTable("the direct call is reported as a layer bypass and no unresolved-handler gap is raised",
			func(handlerSource string) {
				report := scan(handlerSource)

				Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"),
					"the inline handler's own direct call to the data layer must be searched, got %+v", report.ProjectChanges)
				Expect(report.ProjectCoverage).NotTo(BeNil())
				Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeFalse(),
					"an inline arrow or function expression is a searchable handler, got %+v", report.ProjectCoverage.Diagnostics)
			},
			Entry("an inline async arrow passed to app.get", tsInlineArrowHandlerBypass),
			Entry("an inline function expression passed to router.post", tsInlineFunctionExpressionHandlerBypass),
		)
	})

	When("a handler registered as an inline function calls a local helper that reaches the data layer", func() {
		It("is bounded exactly like a named handler: the helper is a not-followed gap, never an unresolved handler", func() {
			report := scan(tsInlineHandlerCallingHelper)

			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_local_call_not_followed_gap")).To(BeTrue(),
				"the helper hop is the depth-1 bound a named handler reports, got %+v", report.ProjectCoverage.Diagnostics)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeFalse(),
				"the inline handler itself resolved, got %+v", report.ProjectCoverage.Diagnostics)
		})
	})
})
