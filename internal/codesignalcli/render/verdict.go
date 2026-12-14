package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// renderNoActiveFindingsVerdict qualifies the verdict from a diagnostic Kind,
// not only report.ProjectCoverage.Complete: Report exposes only head-side
// coverage, and a diff's base side can be incomplete while the head side is
// complete, which the Complete field alone cannot see.
func renderNoActiveFindingsVerdict(b *strings.Builder, report *codesignal.Report) {
	if len(report.ProjectNextActions) > 0 {
		renderCoveredNoMatchVerdict(b, report)
		return
	}

	incompleteProject := projectCoverageIncomplete(report)
	if keepUnqualifiedAllClear(report, incompleteProject) {
		renderAllClear(b, report, unqualifiedAllClearLead(report))
		return
	}

	if isNothingAnalysedUnreadSource(report, incompleteProject) {
		renderAllClear(b, report, nothingAnalysedLead(report))
		return
	}

	var causes []string
	if n := unanalyzedSourceCount(report); n > 0 {
		causes = append(causes, pathCountClause(n))
	}
	if clause := parseFailureClause(report.Diagnostics); clause != "" {
		causes = append(causes, clause)
	}
	if incompleteProject {
		causes = append(causes, "project analysis did not complete")
	}
	causes = append(causes, unplacedImportClauses(report.Diagnostics)...)
	causes = append(causes, worktreeScanClauses(report.Diagnostics)...)
	if len(causes) == 0 {
		causes = append(causes, "additional diagnostics were recorded")
	}
	fmt.Fprintf(b, "%s, but the analysis is incomplete: %s%s.%s%s\n", noActiveFindingsLead(report), terminalList(causes, "; "), policyTrailingClause(report), notSourceSentence(report), layerReachSentence(report))
}

func renderCoveredNoMatchVerdict(b *strings.Builder, report *codesignal.Report) {
	unanalyzed := unanalyzedSourceCount(report)
	if unread := fileReadCauseClauses(report.Diagnostics); len(unread) > 0 {
		causes := unread
		if unanalyzed > 0 {
			causes = append([]string{pathCountClause(unanalyzed)}, causes...)
		}
		fmt.Fprintf(b, "Scan found no configured covered match, but the analysis is incomplete: %s%s.%s%s\n", terminalList(causes, "; "), policyTrailingClause(report), notSourceSentence(report), layerReachSentence(report))
		return
	}
	if unanalyzed == 0 {
		renderCoveredAllClear(b, report)
		return
	}
	fmt.Fprintf(b, "Complete scan found no configured covered match, but %s%s.%s%s\n", pathCountClause(unanalyzed), policyTrailingClause(report), notSourceSentence(report), layerReachSentence(report))
}

// noActiveFindingsLead scopes the all-clear to the severity floor: when a
// floor withheld signals, "no active findings" would claim more than the
// narrowed view can show.
func noActiveFindingsLead(report *codesignal.Report) string {
	if withheld := report.SignalsWithheld; withheld != nil && withheld.BelowMinSeverity > 0 {
		return "No active CodeSignal findings at or above --min-severity " + string(withheld.MinSeverity)
	}
	return "No active CodeSignal findings"
}
