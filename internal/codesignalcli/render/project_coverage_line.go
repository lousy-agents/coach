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
// has no project analysis. The head and the base of a diff are named apart, each with what is known of it.
func renderProjectCoverageLine(b *strings.Builder, report *codesignal.Report) {
	if report.ProjectCoverage == nil {
		return
	}
	baseIncomplete := codesignal.BaseProjectCoverageIncomplete(report.Diagnostics) && report.Scope.Base != ""
	switch {
	case !projectCoverageIncomplete(report):
		b.WriteString("project coverage: complete\n")
	case report.ProjectCoverage.Complete && baseIncomplete:
		fmt.Fprintf(b, "project coverage: head complete; base %s INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings\n", shortRevision(report.Scope.Base))
		writeBaseRemedy(b, report.Scope.Base)
	default:
		writeIncompleteHead(b, report)
		if baseIncomplete {
			fmt.Fprintf(b, "  base %s is INCOMPLETE too, so lifecycle (new/existing/resolved) is unknown for project findings\n", shortRevision(report.Scope.Base))
			writeBaseRemedy(b, report.Scope.Base)
		}
	}
}

func writeIncompleteHead(b *strings.Builder, report *codesignal.Report) {
	b.WriteString("project coverage: INCOMPLETE; the project results below may be partial\n")
	notEvaluated, partlyEvaluated := projectRuleStates(incompleteCauseDiagnostics(report))
	writeRuleLine(b, "not evaluated", notEvaluated)
	writeRuleLine(b, "partly evaluated", partlyEvaluated)
	causes := projectCoverageCauses(report)
	for _, cause := range causes[:min(len(causes), maxFirstScreenCauses)] {
		fmt.Fprintf(b, "  cause: %s\n", strings.ReplaceAll(cause, "\n", "\n    "))
	}
	if more := len(causes) - maxFirstScreenCauses; more > 0 {
		fmt.Fprintf(b, "  and %d more, listed under Project coverage below\n", more)
	}
}

func writeRuleLine(b *strings.Builder, label string, rules []string) {
	if len(rules) > 0 {
		fmt.Fprintf(b, "  %s: %s\n", label, strings.Join(rules, ", "))
	}
}

// writeBaseRemedy says how to see the base's own cause, which a report does not carry. It is an instruction, not a
// command to paste: a fresh checkout reads that revision's own policy, so it does not promise the same conditions.
func writeBaseRemedy(b *strings.Builder, base string) {
	fmt.Fprintf(b, "  to see why, scan base %s on its own: check it out (for example `git worktree add --detach <dir> %s`), then run `coach codesignal --baseline` there\n", base, base)
}

// projectCoverageIncomplete reads the head side from the coverage and either side from the diagnostics, because a
// diff's base side can be incomplete while the head side is complete.
func projectCoverageIncomplete(report *codesignal.Report) bool {
	return (report.ProjectCoverage != nil && !report.ProjectCoverage.Complete) ||
		codesignal.HasProjectCoverageDiagnostic(report.Diagnostics)
}
