package render

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("ReportText project coverage diagnostics (#935)", func() {
	projectDiagnostic := func(code, message, path string) domain.Diagnostic {
		return domain.Diagnostic{Code: code, Message: message, Path: path}
	}
	reportWith := func(baseline bool, diagnostics ...domain.Diagnostic) *codesignal.Report {
		return &codesignal.Report{
			Scope:           codesignal.Scope{Baseline: baseline, Revision: "abc1234"},
			ProjectCoverage: &domain.Coverage{Phase: "go_model_build", Complete: true, Diagnostics: diagnostics},
		}
	}

	When("the same code and message repeat", func() {
		It("collapses them to one line carrying the count, in first-seen order", func() {
			text := ReportText(reportWith(true,
				projectDiagnostic("b_code", "second code", "a.go:1"),
				projectDiagnostic("a_code", "first code", "a.go:2"),
				projectDiagnostic("b_code", "second code", "a.go:3"),
				projectDiagnostic("b_code", "second code", "a.go:4"),
			))

			Expect(text).To(ContainSubstring(
				"  project diagnostic: b_code: second code (3 occurrences)\n" +
					"  project diagnostic: a_code: first code\n"))
		})
	})

	When("one code carries distinct messages", func() {
		It("keeps a line for each message", func() {
			text := ReportText(reportWith(true,
				projectDiagnostic("project_build_error", "root a failed", "a"),
				projectDiagnostic("project_build_error", "root b failed", "b"),
			))

			Expect(text).To(ContainSubstring("  project diagnostic: project_build_error: root a failed\n"))
			Expect(text).To(ContainSubstring("  project diagnostic: project_build_error: root b failed\n"))
			Expect(text).NotTo(ContainSubstring("occurrences"))
		})
	})

	When("distinct codes share one message", func() {
		It("keeps a line for each code", func() {
			text := ReportText(reportWith(true,
				projectDiagnostic("code_a", "same words", "a.go:1"),
				projectDiagnostic("code_b", "same words", "a.go:2"),
			))

			Expect(text).To(ContainSubstring("  project diagnostic: code_a: same words\n"))
			Expect(text).To(ContainSubstring("  project diagnostic: code_b: same words\n"))
			Expect(text).NotTo(ContainSubstring("occurrences"))
		})
	})

	When("a code and message occur exactly once", func() {
		It("prints the line without a count", func() {
			text := ReportText(reportWith(true, projectDiagnostic("only_code", "only message", "a.go:1")))

			Expect(text).To(ContainSubstring("  project diagnostic: only_code: only message\n"))
		})
	})

	DescribeTable("the summary header",
		func(baseline bool, diagnostics []domain.Diagnostic, expected string) {
			report := reportWith(baseline, diagnostics...)
			report.Diagnostics = []codesignal.Diagnostic{{Path: "a.go", Kind: "syntax_errors", Message: "m"}}

			Expect(ReportText(report)).To(ContainSubstring(expected))
		},
		Entry("baseline: names the project diagnostic count beside the report count", true,
			[]domain.Diagnostic{projectDiagnostic("c", "m", "a.go:1"), projectDiagnostic("c", "m", "a.go:2")},
			"diagnostics: 1, project diagnostics: 2\n"),
		Entry("diff: names the project diagnostic count beside the report count", false,
			[]domain.Diagnostic{projectDiagnostic("c", "m", "a.go:1")},
			"diagnostics: 1, project diagnostics: 1\n"),
		Entry("baseline: ends at the report count when there are no project diagnostics", true, nil,
			"diagnostics: 1\n"),
		Entry("diff: ends at the report count when there are no project diagnostics", false, nil,
			"diagnostics: 1\n"),
	)

	When("the report has no project coverage", func() {
		It("ends the header at the report count", func() {
			report := &codesignal.Report{Scope: codesignal.Scope{Baseline: true, Revision: "abc1234"}}

			Expect(ReportText(report)).NotTo(ContainSubstring("project diagnostics"))
		})
	})
})
