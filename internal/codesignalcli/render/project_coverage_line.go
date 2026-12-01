package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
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
	sides := incompleteSides(report)
	switch {
	case !sides.head && !sides.base:
		b.WriteString("project coverage: complete\n")
		writeTestSourcesNote(b, report)
		writeListedJavaScriptTestNote(b, report)
	case !sides.head:
		fmt.Fprintf(b, "project coverage: head complete; base %s INCOMPLETE, so lifecycle (new/existing/resolved) is unknown for project findings\n", shortRevision(report.Scope.Base))
		writeTestSourcesNote(b, report)
		writeListedJavaScriptTestNote(b, report)
		writeBaseCauses(b, report, "  ")
	default:
		writeIncompleteHead(b, report)
		if sides.base {
			fmt.Fprintf(b, "  base %s is INCOMPLETE too, so lifecycle (new/existing/resolved) is unknown for project findings\n", shortRevision(report.Scope.Base))
			writeBaseCauses(b, report, "    ")
		}
	}
}

// writeTestSourcesNote says on the first screen that the scope left unlisted test files out, so a reader of
// `project coverage: complete` knows `--scope all` would read otherwise. It prints nothing when the report carries no
// such diagnostic. It never changes the coverage line it follows.
func writeTestSourcesNote(b *strings.Builder, report *codesignal.Report) {
	if !hasCoverageDiagnostic(report.ProjectCoverage, domain.DiagTestSourcesUnlisted) {
		return
	}
	unlisted := report.ProjectCoverage.Counts[domain.CountTestSourcesUnlisted]
	subject := fmt.Sprintf("%d test files are", unlisted)
	if unlisted == 1 {
		subject = "1 test file is"
	}
	fmt.Fprintf(b, "note (this result is unaffected): %s listed by no tsconfig.json, so --scope all would report coverage incomplete\n", subject)
}

// writeListedJavaScriptTestNote is the same note for the JavaScript test files that a tsconfig lists and the production
// scope leaves out. It prints nothing when the report carries no such diagnostic, and never changes the line it follows.
func writeListedJavaScriptTestNote(b *strings.Builder, report *codesignal.Report) {
	if !hasCoverageDiagnostic(report.ProjectCoverage, domain.DiagTestSourcesListedNotAnalysed) {
		return
	}
	left := report.ProjectCoverage.Counts[domain.CountTestSourcesListedNotAnalysed]
	subject := fmt.Sprintf("%d JavaScript test files are", left)
	if left == 1 {
		subject = "1 JavaScript test file is"
	}
	fmt.Fprintf(b, "note (this result is unaffected): %s listed by a tsconfig.json and not analysed, so --scope all would report coverage incomplete\n", subject)
}

func hasCoverageDiagnostic(coverage *domain.Coverage, code string) bool {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == code {
			return true
		}
	}
	return false
}

func writeIncompleteHead(b *strings.Builder, report *codesignal.Report) {
	b.WriteString("project coverage: INCOMPLETE; the project results below may be partial\n")
	notEvaluated, partlyEvaluated := projectRuleStates(incompleteCauseDiagnostics(report.ProjectCoverage))
	writeRuleLine(b, "not evaluated", notEvaluated)
	writeRuleLine(b, "partly evaluated", partlyEvaluated)
	writeCauses(b, projectCoverageCauses(report), "  ", "under Project coverage below")
}

// writeCauses prints up to maxFirstScreenCauses causes, each with its continuation lines indented under it, and says
// where the rest are listed. The head's and the base's causes are printed by this one rule.
func writeCauses(b *strings.Builder, causes []string, indent, whereListed string) {
	for _, cause := range causes[:min(len(causes), maxFirstScreenCauses)] {
		fmt.Fprintf(b, "%scause: %s\n", indent, strings.ReplaceAll(cause, "\n", "\n"+indent+"  "))
	}
	if more := len(causes) - maxFirstScreenCauses; more > 0 {
		fmt.Fprintf(b, "%sand %d more, listed %s\n", indent, more, whereListed)
	}
}

// writeBaseCauses names the base's own causes from the coverage the report carries for it. A base that was
// unavailable, or whose coverage names no cause, leaves nothing to name, so the reader is told how to see why.
func writeBaseCauses(b *strings.Builder, report *codesignal.Report, indent string) {
	causes := baseCoverageCauses(report)
	if len(causes) == 0 {
		writeBaseRemedy(b, report.Scope.Base)
		return
	}
	writeCauses(b, causes, indent, "under base_project_coverage in --format json")
}

func writeRuleLine(b *strings.Builder, label string, rules []string) {
	if len(rules) > 0 {
		fmt.Fprintf(b, "  %s: %s\n", label, strings.Join(rules, ", "))
	}
}

// writeBaseRemedy says how to see the base's own cause, for a report that carries none. It is an instruction, not a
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
