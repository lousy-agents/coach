package main

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/render"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// The report says no more than the search checked (#1136, Key A's blockers on the first head). "no direct bypass found" is a
// claim about every handler in scope, so it is printed only when the search ran to the end and found none; a handler the
// search never read, a search cut short, and a reported bypass each leave it out, with the warning main emits left in.
var _ = Describe("The TypeScript bypass claims are printed only where the search backs them", Label("ts-project-backend"), func() {
	const noDirectBypass = "no direct bypass found"
	const noDirectLayerBypass = "no direct layer bypass found"
	const boundLine = "layer bypass: checks only calls in the handler's own body"
	// tsInlineArrowHandlerFile registers its handler as an inline arrow function that calls the sink directly, the most common
	// Express shape. The walk does not take the arrow as a source, so the handler goes unsearched.
	const tsInlineArrowHandlerFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\napp.get(\"/users\", async (req, res) => {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n});\n"

	scan := func(repo string, extra ...string) (text, jsonOut []byte, exitCode int) {
		base := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, base...), append(extra, "--format=json")...)...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, base...), append(extra, "--format=text")...)...)
		return text, jsonOut, exitCode
	}

	bypassValue := func(jsonOut []byte) string {
		provenance := decodeCoachReport(jsonOut).ProjectProvenance
		Expect(provenance).NotTo(BeNil())
		return provenance.Head.Coverage.Bypass
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("a handler is an inline arrow function that was never searched", func() {
		It("keeps main's reading: bypass phase complete, the incomplete-coverage warning, and no all-clear anywhere", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsInlineArrowHandlerFile})

			text, jsonOut, exitCode := scan(repo)

			report := decodeCoachReport(jsonOut)
			Expect(exitCode).To(Equal(0))
			Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_unresolved_handler_gap")).To(BeTrue(), "the arrow handler is the gap: %+v", report.ProjectCoverage.Diagnostics)
			Expect(bypassValue(jsonOut)).To(Equal("complete"), "only a left-unfollowed local call makes a search bounded")
			var kinds []string
			for _, diagnostic := range report.Diagnostics {
				kinds = append(kinds, diagnostic.Kind)
			}
			Expect(kinds).To(ContainElement("project_layer_bypass_coverage_incomplete"), "the warning main emits for a handler that went unsearched")
			Expect(string(text)).NotTo(ContainSubstring(noDirectBypass), "the handler's body was never read: %s", text)
			Expect(string(text)).NotTo(ContainSubstring(noDirectLayerBypass), "%s", text)
			Expect(firstScreenOf(string(text))).NotTo(ContainSubstring("project coverage: bounded"), "%s", firstScreenOf(string(text)))
		})
	})

	When("the search was cut short because the required layer matches nothing", func() {
		It("exits 3 and says no all-clear on the first screen or in the verdict", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/bypass.ts": tsHandlersBypassFile})
			commitFile(repo, "project.json", tsLayerBypassAmbiguousConfigJSON)

			text, jsonOut, exitCode := scan(repo)

			Expect(exitCode).To(Equal(3), "stdout: %.400s", jsonOut)
			Expect(bypassValue(jsonOut)).To(Equal("incomplete"))
			Expect(string(text)).NotTo(ContainSubstring(noDirectBypass), "a search that did not run to the end found nothing it can name: %s", text)
			Expect(string(text)).NotTo(ContainSubstring(noDirectLayerBypass), "%s", text)
		})
	})

	When("the search reports a bypass", func() {
		It("states the bound without the no-finding clause, and the verdict makes no all-clear claim", func() {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/bypass.ts": tsHandlersBypassFile})

			text, jsonOut, _ := scan(repo)

			Expect(projectChangeRuleIDs(decodeCoachReport(jsonOut).ProjectChanges)).To(HaveKey("architecture.layer_bypass"))
			Expect(firstScreenOf(string(text))).To(ContainSubstring(boundLine))
			Expect(string(text)).NotTo(ContainSubstring(noDirectBypass), "next to a reported bypass the clause would contradict it: %s", text)
			Expect(string(text)).NotTo(ContainSubstring(noDirectLayerBypass), "%s", text)
		})
	})

	When("a call to a helper function was left unfollowed", func() {
		It("says on the first screen that calls through helper functions were not searched", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts": tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":     tsBoundedHelperFile,
			})

			text, _, _ := scan(repo)

			Expect(firstScreenOf(string(text))).To(ContainSubstring("; calls through helper functions were not searched"), "%s", firstScreenOf(string(text)))
		})
	})
})

// A diff whose head is bounded and whose base is incomplete names the head as bounded and keeps the bound line (#1136).
var _ = Describe("The first screen of a diff with a bounded head and an incomplete base", func() {
	It("says the head is bounded, not complete, and states the bypass bound", func() {
		builder, err := codesignal.New(codesignal.Options{ProjectEnabled: true})
		Expect(err).NotTo(HaveOccurred())
		const baseSHA = "0123456789abcdef0123456789abcdef01234567"
		model := domain.Coverage{Phase: "ts_sidecar_build", Complete: true}
		report, err := builder.Build(context.Background(), codesignal.Input{
			Language:                 "typescript",
			Scope:                    codesignal.Scope{Base: baseSHA, Revision: "abc1234"},
			ProjectBaseAnalyzed:      true,
			ProjectCoverage:          &model,
			HeadModelCoverage:        &model,
			HeadBypassCoverage:       &domain.Coverage{Phase: codesignal.BypassPhaseBounded, Complete: true},
			HeadReachabilityCoverage: &domain.Coverage{Phase: "ts_reachability", Complete: false},
			BaseProjectCoverage:      &domain.Coverage{Phase: "ts_sidecar_build", Complete: false, Diagnostics: []domain.Diagnostic{{Code: "project_base_a", Message: "project_base_a message"}}},
		})
		Expect(err).NotTo(HaveOccurred())

		screen := firstScreenOf(render.ReportText(report))

		Expect(screen).To(ContainSubstring("project coverage: head bounded; base 0123456789ab INCOMPLETE"), "%s", screen)
		Expect(strings.Contains(screen, "project coverage: head complete")).To(BeFalse(), "%s", screen)
		Expect(screen).To(ContainSubstring("layer bypass: checks only calls in the handler's own body; calls through helper functions were not searched"), "%s", screen)
	})
})

// The no-finding claim has two guards that each stand alone: the provenance must say the search ran to the end, and the head
// must carry no diagnostic that a handler went unsearched or the search was cut short. Each row flips one and leaves the other.
var _ = Describe("The bypass no-finding claim needs both the provenance and the absence of the incomplete diagnostic", func() {
	const baseModelRevision = "abc1234"
	render1 := func(bypass domain.Coverage, diagnostics []codesignal.Diagnostic) string {
		builder, err := codesignal.New(codesignal.Options{ProjectEnabled: true})
		Expect(err).NotTo(HaveOccurred())
		model := domain.Coverage{Phase: "ts_sidecar_build", Complete: true}
		report, err := builder.Build(context.Background(), codesignal.Input{
			Language:                 "typescript",
			Scope:                    codesignal.Scope{Revision: baseModelRevision},
			Diagnostics:              diagnostics,
			ProjectCoverage:          &model,
			HeadModelCoverage:        &model,
			HeadBypassCoverage:       &bypass,
			HeadReachabilityCoverage: &domain.Coverage{Phase: "ts_reachability", Complete: true},
		})
		Expect(err).NotTo(HaveOccurred())
		return render.ReportText(report)
	}
	incompleteWarning := []codesignal.Diagnostic{{Kind: "project_layer_bypass_coverage_incomplete", Message: "absence of a witness does not mean no bypass exists"}}

	It("is printed when the search ran to the end and nothing says a handler went unsearched (the control)", func() {
		text := render1(domain.Coverage{Phase: "ts_layer_bypass", Complete: true}, nil)

		Expect(text).To(ContainSubstring("no direct bypass found"))
		Expect(text).To(ContainSubstring("no direct layer bypass found"))
	})

	It("is not printed when the provenance says the search was cut short, though no diagnostic says so", func() {
		text := render1(domain.Coverage{Phase: "ts_layer_bypass", Complete: false}, nil)

		Expect(text).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		Expect(text).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	})

	It("is not printed when the head carries the incomplete diagnostic, though the provenance says complete", func() {
		text := render1(domain.Coverage{Phase: "ts_layer_bypass", Complete: true}, incompleteWarning)

		Expect(text).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		Expect(text).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	})
})
