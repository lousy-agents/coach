package render

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// The covered all-clear ("No layer findings in ...") says every changed file was read. A project scan whose project model is
// complete can still hold a changed file that did not parse, so that file takes the verdict out of the all-clear and into the
// qualified form. Each row flips the outcome by one clause of coveredAllClearApplies and of the cause list alone.
var _ = Describe("ReportText verdict of a covered project scan that holds a file that could not be parsed", func() {
	const (
		coveredLead   = "\nNo layer findings in files inside declared layers.\n"
		qualifiedLead = "\nScan found no configured covered match, but the analysis is incomplete: "
	)
	syntaxErrors := func(path string) codesignal.Diagnostic {
		return codesignal.Diagnostic{Kind: "syntax_errors", Path: path, Message: "m"}
	}
	covered := func(diagnostics ...codesignal.Diagnostic) *codesignal.Report {
		report := policyReport(policyLayouts[0], nil)
		report.ProjectNextActions = []codesignal.ProjectNextAction{{Kind: "record_baseline"}}
		report.Diagnostics = diagnostics
		return report
	}

	It("keeps the covered all-clear when no file failed to parse", func() {
		text := ReportText(covered())

		Expect(text).To(ContainSubstring(coveredLead))
		Expect(text).NotTo(ContainSubstring("could not be parsed"))
	})

	It("leaves the covered all-clear for the qualified verdict when only a changed file failed to parse", func() {
		text := ReportText(covered(syntaxErrors("b.ts")))

		Expect(text).To(ContainSubstring(qualifiedLead + "1 file could not be parsed and was analyzed only in part (b.ts).\n"))
		Expect(text).NotTo(ContainSubstring("No layer findings"))
	})

	It("keeps the covered all-clear when the only syntax error is the base revision's", func() {
		text := ReportText(covered(codesignal.Diagnostic{Kind: "base_syntax_errors", Path: "b.ts", Message: "m"}))

		Expect(text).To(ContainSubstring(coveredLead))
		Expect(text).NotTo(ContainSubstring("could not be parsed"))
	})

	It("keeps the covered all-clear when a syntax_errors diagnostic names no path", func() {
		Expect(ReportText(covered(syntaxErrors("")))).To(ContainSubstring(coveredLead))
	})

	It("counts only the head's file when the base revision also failed to parse, on another path and on the same one", func() {
		text := ReportText(covered(
			codesignal.Diagnostic{Kind: "base_syntax_errors", Path: "old.ts", Message: "m"},
			codesignal.Diagnostic{Kind: "base_syntax_errors", Path: "b.ts", Message: "m"},
			syntaxErrors("b.ts"),
		))

		Expect(text).To(ContainSubstring(qualifiedLead + "1 file could not be parsed and was analyzed only in part (b.ts).\n"))
	})

	It("puts the path count before the parse failure when a path was also not analyzed", func() {
		report := covered(syntaxErrors("b.ts"))
		report.Summary.FilesUnanalyzed = 2

		Expect(ReportText(report)).To(ContainSubstring(qualifiedLead +
			"2 paths were not analyzed; 1 file could not be parsed and was analyzed only in part (b.ts).\n"))
	})

	It("puts the parse failure before an import that did not resolve", func() {
		report := covered(syntaxErrors("b.ts"), codesignal.Diagnostic{Kind: codesignal.DiagKindProjectImportUnresolved, Path: "a.ts", Message: "./x"})

		Expect(ReportText(report)).To(ContainSubstring(qualifiedLead +
			"1 file could not be parsed and was analyzed only in part (b.ts); 1 import did not resolve, so layer rules cannot tell whether it crosses a layer.\n"))
	})

	It("still says an unresolved import alone qualifies the verdict", func() {
		report := covered(codesignal.Diagnostic{Kind: codesignal.DiagKindProjectImportUnresolved, Path: "a.ts", Message: "./x"})

		Expect(ReportText(report)).To(ContainSubstring(qualifiedLead + "1 import did not resolve"))
	})

	It("prints the layer-membership count once and never describes the scope as inside a declared layer", func() {
		report := covered(syntaxErrors("b.ts"))
		report.LayerMembership = &codesignal.LayerMembershipReport{Head: codesignal.LayerMembershipRevisionReport{AnalyzedFiles: 4, FilesOutsideLayers: 1}}

		text := ReportText(report)

		Expect(text).To(ContainSubstring(qualifiedLead + "1 file could not be parsed"))
		Expect(text).To(ContainSubstring("1 of 4 project files under the configured roots sit outside every declared layer"))
		Expect(text).NotTo(ContainSubstring("inside a declared layer"))
	})

	It("prints no separate layer-membership line while the covered all-clear holds, because the verdict already says it", func() {
		report := covered()
		report.LayerMembership = &codesignal.LayerMembershipReport{Head: codesignal.LayerMembershipRevisionReport{AnalyzedFiles: 4, FilesOutsideLayers: 1}}

		text := ReportText(report)

		Expect(text).To(ContainSubstring("No layer findings. 3 of 4 project files are inside a declared layer"))
		Expect(text).NotTo(ContainSubstring("sit outside every declared layer"))
	})

	DescribeTable("prints the layer-membership count beside the verdict when one clause alone takes the scan out of the covered all-clear",
		func(adjust func(*codesignal.Report)) {
			report := covered()
			report.LayerMembership = &codesignal.LayerMembershipReport{Head: codesignal.LayerMembershipRevisionReport{AnalyzedFiles: 4, FilesOutsideLayers: 1}}
			adjust(report)

			Expect(ReportText(report)).To(ContainSubstring("1 of 4 project files under the configured roots sit outside every declared layer"))
		},
		Entry("no project next actions", func(r *codesignal.Report) { r.ProjectNextActions = nil }),
		Entry("an import that did not resolve", func(r *codesignal.Report) {
			r.Diagnostics = []codesignal.Diagnostic{{Kind: codesignal.DiagKindProjectImportUnresolved, Path: "a.ts", Message: "./x"}}
		}),
		Entry("a file that could not be parsed", func(r *codesignal.Report) { r.Diagnostics = []codesignal.Diagnostic{syntaxErrors("b.ts")} }),
		Entry("a path that was not analyzed", func(r *codesignal.Report) { r.Summary.FilesUnanalyzed = 1 }),
	)

	It("counts a file once when several diagnostics share its path, and counts the rest past three", func() {
		text := ReportText(covered(syntaxErrors("d.ts"), syntaxErrors("a.ts"), syntaxErrors("a.ts"), syntaxErrors("c.ts"), syntaxErrors("b.ts"), syntaxErrors("e.ts")))

		Expect(text).To(ContainSubstring(qualifiedLead + "5 files could not be parsed and were analyzed only in part (a.ts, b.ts, c.ts and 2 more).\n"))
	})
})
