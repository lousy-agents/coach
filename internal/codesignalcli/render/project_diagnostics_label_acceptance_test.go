package render

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RenderText header explains project diagnostics", func() {
	const explanation = "project diagnostics counts the project analysis's own diagnostics; they are itemised under Project coverage below"

	withProjectDiagnostics := func(baseline bool, diagnostics ...domain.Diagnostic) *codesignal.Report {
		report := &codesignal.Report{
			Scope:           codesignal.Scope{AppliedScope: "production"},
			ProjectCoverage: &domain.Coverage{Phase: "go_model_build", Complete: true, Diagnostics: diagnostics},
		}
		if baseline {
			report.Scope = codesignal.Scope{Baseline: true, Revision: "abc1234"}
		}
		return report
	}

	DescribeTable("when the header prints a project diagnostics count",
		func(baseline bool) {
			text := ReportText(withProjectDiagnostics(baseline, domain.Diagnostic{Code: "c", Message: "m", Path: "a.go:1"}))

			Expect(strings.Split(text, "\n")).To(ContainElement(explanation))
		},
		Entry("in a diff report", false),
		Entry("in a baseline report", true),
	)

	When("the header prints no project diagnostics count", func() {
		It("prints no explanation", func() {
			Expect(ReportText(withProjectDiagnostics(false))).NotTo(ContainSubstring("project diagnostics counts"))
		})
	})
})
