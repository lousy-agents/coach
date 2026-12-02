package codesignal_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// A bypass search that its budget cut short is incomplete for the bypass phase alone, and the lifecycle is given the model
// phase's coverage, as the CLI gives it: a layer violation from the model phase,
// which completed, stays introduced, and only the layer-bypass finding reads unknown (#1136).
var _ = Describe("A bypass-phase budget that was exceeded degrades only the layer-bypass lifecycle", func() {
	cutShortBypass := domain.Coverage{
		Phase:       "bypass",
		Complete:    false,
		Diagnostics: []domain.Diagnostic{{Code: domain.DiagLayerBypassBudgetExceeded}},
	}

	lifecycleOf := func(report *codesignal.Report, ruleID string) codesignal.Lifecycle {
		for _, change := range report.ProjectChanges {
			if change.RuleID == ruleID {
				return change.Lifecycle
			}
		}
		Fail("no project change for " + ruleID)
		return ""
	}

	cutShortInput := func(head, base []codesignal.ProjectChange) codesignal.Input {
		return codesignal.Input{
			Language:            "typescript",
			Scope:               codesignal.Scope{Revision: "HEAD_SHA", Base: "BASE_SHA"},
			ProjectBaseAnalyzed: true,
			HeadProjectScope:    ref(headProjectScope()),
			BaseProjectScope:    ref(headProjectScope()),
			HeadModelCoverage:   ref(completeCoverage("model")),
			HeadBypassCoverage:  ref(cutShortBypass),
			BaseModelCoverage:   ref(completeCoverage("model")),
			BaseBypassCoverage:  ref(completeCoverage("bypass")),
			ProjectCoverage:     &domain.Coverage{Phase: "full", Complete: true},
			BaseProjectCoverage: &domain.Coverage{Phase: "full", Complete: true},
			ProjectChanges:      head,
			BaseProjectChanges:  base,
		}
	}

	It("keeps an introduced layer_violation introduced, and the bypass phase incomplete", func() {
		report := build(codesignal.Options{ProjectEnabled: true}, cutShortInput(
			[]codesignal.ProjectChange{projectChange("layer:handlers->db", "architecture.layer_violation")}, nil))

		Expect(lifecycleOf(report, "architecture.layer_violation")).To(Equal(codesignal.Lifecycle("introduced")), "the model phase completed")
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(report.ProjectProvenance.Head.Coverage.Model).To(Equal("complete"))
	})

	It("keeps a layer_violation the head no longer has resolved, and reads a layer_bypass it no longer shows as unknown", func() {
		report := build(codesignal.Options{ProjectEnabled: true}, cutShortInput(nil, []codesignal.ProjectChange{
			projectChange("layer:handlers->db", "architecture.layer_violation"),
			projectChange("bypass:handlers->db", "architecture.layer_bypass"),
		}))

		Expect(report.ProjectSummary.ResolvedChanges).To(Equal(1), "the layer_violation: the model phase completed on both sides: %+v", report.ProjectSummary)
		Expect(report.ProjectSummary.UnknownChanges).To(Equal(1), "the layer_bypass: the search that would have found the witness was cut short: %+v", report.ProjectSummary)
		Expect(lifecycleOf(report, "architecture.layer_bypass")).To(Equal(codesignal.Lifecycle("unknown")))
	})
})
