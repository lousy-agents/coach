package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// tsInlineArrowHandlerFile registers its handler as an inline arrow function that calls the sink directly, the usual Express
// shape. The walk does not take the arrow as a source, so the handler goes unsearched.
const tsInlineArrowHandlerFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\napp.get(\"/users\", async (req, res) => {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

// A call left unfollowed makes the search bounded whatever else the walk left unverified (#1136, Key A's blockers on the second
// head). The incomplete-coverage warning is withheld only when helper calls are the sole gap, and never for a search cut short.
var _ = Describe("The TypeScript bypass bound holds beside another gap and under a search cut short", Label("ts-project-backend"), func() {
	scan := func(repo string) (text []byte, report *codesignal.Report, exitCode int) {
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		return text, decodeCoachReport(jsonOut), exitCode
	}
	diagnosticKinds := func(report *codesignal.Report) []string {
		var kinds []string
		for _, diagnostic := range report.Diagnostics {
			kinds = append(kinds, diagnostic.Kind)
		}
		return kinds
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("one handler calls a helper and another handler is an inline arrow function", func() {
		It("reads bounded, keeps the warning for the unsearched handler, states the helper bound, and makes no all-clear claim", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts":  tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":      tsBoundedHelperFile,
				"pkg/handlers/inline.ts": tsInlineArrowHandlerFile,
			})

			text, report, exitCode := scan(repo)

			Expect(exitCode).To(Equal(0), "the search ran to the end, so the gate does not fire")
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_local_call_not_followed_gap")).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("bounded"), "a helper call was left unfollowed, whatever else was")
			Expect(diagnosticKinds(report)).To(ContainElement("project_layer_bypass_coverage_incomplete"), "the inline handler was never searched")
			screen := firstScreenOf(string(text))
			Expect(screen).To(ContainSubstring("project coverage: bounded"), "%s", screen)
			Expect(screen).To(ContainSubstring("; calls through helper functions were not searched"), "%s", screen)
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
		})
	})

	When("the search was cut short and the helper files carry calls the walk leaves unfollowed", func() {
		It("is incomplete, exits 3, and keeps the incomplete-coverage warning", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts": tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":     tsBoundedHelperFile,
			})
			commitFile(repo, "project.json", tsLayerBypassAmbiguousConfigJSON)

			_, report, exitCode := scan(repo)

			Expect(exitCode).To(Equal(3))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(diagnosticKinds(report)).To(ContainElement("project_layer_bypass_coverage_incomplete"), "a cut-short search is not excused by a helper-call gap")
		})
	})
})
