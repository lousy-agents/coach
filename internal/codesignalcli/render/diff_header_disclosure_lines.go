package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// renderComparisonLine names both ends of a --base comparison. A --worktree scan is left to the worktree line, which
// already names the revision and the merge base.
func renderComparisonLine(b *strings.Builder, scope codesignal.Scope) {
	if scope.Base == "" || scope.Revision == "" || scope.Worktree != nil {
		return
	}
	if scope.BaseRef == "" {
		fmt.Fprintf(b, "comparing merge base %s with %s\n", scope.Base, scope.Revision)
		return
	}
	fmt.Fprintf(b, "comparing merge base %s of %s with %s\n", scope.Base, scope.BaseRef, scope.Revision)
}

func renderFilteredExplanation(b *strings.Builder, report *codesignal.Report) {
	if report.Coverage == nil || report.Scope.AppliedScope == "all" {
		return
	}
	if filtered := sumCoverageGroups(report.Coverage.Excluded); filtered > 0 {
		fmt.Fprintf(b, "filtered: %d files were excluded by scope and not analyzed; they are itemised under Coverage below\n", filtered)
	}
}

// renderLifecycleTotals puts what the change added next to what it left, on the first screen. The Project summary line
// counts project findings alone, so an introduced file-local signal would otherwise show nowhere above the findings.
func renderLifecycleTotals(b *strings.Builder, report *codesignal.Report) {
	introduced, existing, unknown := report.Summary.IntroducedSignals, report.Summary.ExistingSignals, report.Summary.UnknownSignals
	if introduced == 0 && existing == 0 && unknown == 0 {
		return
	}
	project := 0
	if report.ProjectSummary != nil {
		project = min(report.ProjectSummary.IntroducedChanges, introduced)
	}
	fmt.Fprintf(b, "introduced: %d (%d file-local, %d project), existing: %d", introduced, introduced-project, project, existing)
	if unknown > 0 {
		fmt.Fprintf(b, ", unknown: %d (lifecycle could not be determined)", unknown)
	}
	b.WriteString("\n")
}
