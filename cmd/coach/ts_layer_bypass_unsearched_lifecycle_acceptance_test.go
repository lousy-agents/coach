package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// An unentered route handler makes the bypass search incomplete (exit 3, provenance, causes, first screen), and says nothing
// about the layer-violation evaluation, which completed: a forbidden import added beside such a handler is still introduced
// (#1136, Key B). Only a model or a bypass search that was cut short makes lifecycle unknown.
var _ = Describe("An unentered route handler does not degrade the lifecycle of a finding from a phase that completed", Label("ts-project-backend"), func() {
	layerViolations := func(report *codesignal.Report) []codesignal.ProjectChange {
		var violations []codesignal.ProjectChange
		for _, change := range report.ProjectChanges {
			if change.RuleID == "architecture.layer_violation" {
				violations = append(violations, change)
			}
		}
		return violations
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("keeps a forbidden import added beside an inline handler introduced, in a --base diff", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsInlineArrowHandlerFile})
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersImportingDB)

		stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage", "--format=json")

		report := decodeCoachReport(stdout)
		Expect(exitCode).To(Equal(3), "the search left a handler unentered: stderr: %s", stderr)
		violations := layerViolations(report)
		Expect(violations).To(HaveLen(1), "%+v", report.ProjectChanges)
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")), "the layer-violation evaluation completed")
		Expect(report.ProjectSummary.IntroducedChanges).To(Equal(1), "%+v", report.ProjectSummary)
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
	})

	It("keeps it baseline in a --baseline scan, and does not say layer_violation was not evaluated", func() {
		repo := boundedBypassRepo(map[string]string{
			"pkg/handlers/users.ts": tsInlineArrowHandlerFile,
			"pkg/handlers/bad.ts":   tsRealHandlersImportingDB,
		})

		jsonOut, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		text, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=text")

		violations := layerViolations(decodeCoachReport(jsonOut))
		Expect(violations).To(HaveLen(1))
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("baseline")))
		screen := firstScreenOf(string(text))
		Expect(screen).To(ContainSubstring("partly evaluated: architecture.layer_bypass"), "the search ran on the handlers it entered: %s", screen)
		Expect(screen).NotTo(ContainSubstring("architecture.layer_violation"), "the layer-violation evaluation completed: %s", screen)
	})

	It("still degrades a finding to unknown when the search was cut short", func() {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": tsInlineArrowHandlerFile})
		commitFile(repo, "project.json", tsLayerBypassAmbiguousConfigJSON)
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/handlers/bad.ts", tsRealHandlersImportingDB)

		stdout, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		violations := layerViolations(decodeCoachReport(stdout))
		Expect(violations).To(HaveLen(1))
		Expect(violations[0].Lifecycle).To(Equal(codesignal.Lifecycle("unknown")), "a search cut short is the documented case that makes lifecycle unknown")
	})
})
