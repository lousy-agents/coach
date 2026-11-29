package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// maxFirstScreenCauses bounds the causes the header names, so a scan that fails everywhere still opens on one screen;
// the Project coverage section further down lists every one.
const maxFirstScreenCauses = 3

// renderProjectCoverageLine says, directly under the scan's summary, whether project analysis completed, so a reader
// who stops at the header cannot take a partial project result for a complete one. It prints nothing for a scan that
// has no project analysis.
func renderProjectCoverageLine(b *strings.Builder, report *codesignal.Report) {
	if report.ProjectCoverage == nil {
		return
	}
	if !projectCoverageIncomplete(report) {
		b.WriteString("project coverage: complete\n")
		return
	}
	b.WriteString("project coverage: INCOMPLETE; the project results below may be partial\n")
	if rules := unevaluatedProjectRules(incompleteCauseDiagnostics(report)); len(rules) > 0 {
		fmt.Fprintf(b, "  not evaluated: %s\n", strings.Join(rules, ", "))
	}
	causes := projectCoverageCauses(report)
	for _, cause := range causes[:min(len(causes), maxFirstScreenCauses)] {
		fmt.Fprintf(b, "  cause: %s\n", cause)
	}
	if more := len(causes) - maxFirstScreenCauses; more > 0 {
		fmt.Fprintf(b, "  and %d more, listed under Project coverage below\n", more)
	}
}

// projectCoverageIncomplete reads the head side from the coverage and either side from the diagnostics, because a
// diff's base side can be incomplete while the head side is complete.
func projectCoverageIncomplete(report *codesignal.Report) bool {
	return (report.ProjectCoverage != nil && !report.ProjectCoverage.Complete) ||
		codesignal.HasProjectCoverageDiagnostic(report.Diagnostics)
}
