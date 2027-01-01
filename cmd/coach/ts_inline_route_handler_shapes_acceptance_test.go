package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// tsInlineShapesPrelude declares a receiver whose get takes any number of handlers, so one registration can put middleware
// before the inline handler, and a named middleware the search enters without finding the data layer.
const tsInlineShapesPrelude = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n" +
	"interface Handler {\n  (req: unknown, res: unknown): void | Promise<void>;\n}\n" +
	"interface App {\n  get(path: string, ...handlers: Handler[]): void;\n}\n" +
	"declare const app: App;\n\n" +
	"function auth(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"

// inlineHandler is an inline handler of one shape whose body calls the data layer directly, or only logs.
func inlineHandler(shape string, callsDataLayer bool) string {
	body := "  console.log(req, res);\n"
	if callsDataLayer {
		body = "  void prisma.user.findMany();\n" + body
	}
	switch shape {
	case "arrow":
		return "(req, res) => {\n" + body + "}"
	case "async arrow":
		return "async (req, res) => {\n" + body + "}"
	}
	return "function (req, res) {\n" + body + "}"
}

func inlineRegistration(shape string, afterMiddleware, callsDataLayer bool) string {
	arguments := "\"/users\", "
	if afterMiddleware {
		arguments += "auth, "
	}
	return tsInlineShapesPrelude + "\napp.get(" + arguments + inlineHandler(shape, callsDataLayer) + ");\n"
}

var _ = Describe("coach codesignal --project-language typescript enters every inline handler shape, alone or after middleware (#1162)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(source string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, "pkg/handlers/inline.ts", source)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	unresolvedHandlerGap := func(report *codesignal.Report) bool {
		return report.ProjectCoverage != nil && containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")
	}

	DescribeTable("reports the inline handler's direct call to the data layer as a bypass, and raises no unresolved-handler gap",
		func(shape string, afterMiddleware bool) {
			report, _ := scan(inlineRegistration(shape, afterMiddleware, true))

			Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
			Expect(unresolvedHandlerGap(report)).To(BeFalse(), "%+v", report.ProjectCoverage)
		},
		Entry("an inline arrow", "arrow", false),
		Entry("an inline async arrow", "async arrow", false),
		Entry("an inline function expression", "function expression", false),
		Entry("an inline arrow after middleware", "arrow", true),
		Entry("an inline async arrow after middleware", "async arrow", true),
		Entry("an inline function expression after middleware", "function expression", true),
	)

	DescribeTable("finds no bypass in an inline handler that calls no data layer, completes the search, and exits 0 under --fail-on-incomplete-coverage",
		func(shape string, afterMiddleware bool) {
			report, exitCode := scan(inlineRegistration(shape, afterMiddleware, false))

			Expect(projectChangeRuleIDs(report.ProjectChanges)).NotTo(HaveKey("architecture.layer_bypass"), "%+v", report.ProjectChanges)
			Expect(unresolvedHandlerGap(report)).To(BeFalse(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
			Expect(exitCode).To(Equal(0))
		},
		Entry("an inline arrow", "arrow", false),
		Entry("an inline async arrow", "async arrow", false),
		Entry("an inline function expression", "function expression", false),
		Entry("an inline arrow after middleware", "arrow", true),
		Entry("an inline async arrow after middleware", "async arrow", true),
		Entry("an inline function expression after middleware", "function expression", true),
	)

	It("does not read an inline handler that loads a module through a bare dynamic import as clean, and exits 3 under --fail-on-incomplete-coverage", func() {
		report, exitCode := scan(tsInlineShapesPrelude + "\napp.get(\"/lazy\", async (req, res) => {\n  await import(\"../util/users\");\n  console.log(req, res);\n});\n")

		Expect(report.ProjectCoverage).NotTo(BeNil())
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_dynamic_import_gap")).To(BeTrue(), "%+v", report.ProjectCoverage)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(exitCode).To(Equal(3))
	})
})
