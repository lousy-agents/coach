package render

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RenderText header explains project diagnostics", func() {
	const explanation = "project diagnostics: notes the project model recorded while building (e.g. unresolved imports, skipped files, limits); grouped by code under Project coverage below"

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

			Expect(strings.Split(text, "\n")).To(ContainElement(HavePrefix(explanation)))
		},
		Entry("in a diff report", false),
		Entry("in a baseline report", true),
	)

	When("several codes were recorded", func() {
		It("names the most frequent codes with their counts inline", func() {
			text := ReportText(withProjectDiagnostics(false,
				domain.Diagnostic{Code: "unresolved_import", Message: "m", Path: "a.go:1"},
				domain.Diagnostic{Code: "skipped_file", Message: "m", Path: "b.go"},
				domain.Diagnostic{Code: "unresolved_import", Message: "m", Path: "c.go:1"},
				domain.Diagnostic{Code: "unresolved_import", Message: "m", Path: "d.go:1"},
			))

			Expect(strings.Split(text, "\n")).To(ContainElement(explanation + ": unresolved_import 3, skipped_file 1"))
		})
	})

	When("the header prints no project diagnostics count", func() {
		It("prints no explanation", func() {
			Expect(ReportText(withProjectDiagnostics(false))).NotTo(ContainSubstring("project diagnostics: notes"))
		})
	})
})
