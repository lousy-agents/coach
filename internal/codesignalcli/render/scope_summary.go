package render

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func renderReportSummary(b *strings.Builder, report *codesignal.Report) {
	if report.Scope.Baseline {
		renderBaselineSummary(b, report)
		return
	}
	renderDiffSummary(b, report)
	renderPolicyDisclosure(b, report)
	renderWorktreeLine(b, report)
	renderProjectDiagnosticsLegend(b, report)
	renderComparisonLine(b, report.Scope)
	renderFilteredExplanation(b, report)
	renderLifecycleTotals(b, report)
}

func renderDiffSummary(b *strings.Builder, report *codesignal.Report) {
	switch report.Scope.AppliedScope {
	case "all":
		fmt.Fprintf(b, "scope: all (no scope filtering applied), ")
	case "":
	default:
		var filtered int
		if report.Coverage != nil {
			filtered = sumCoverageGroups(report.Coverage.Excluded)
		}
		fmt.Fprintf(b, "scope: %s, filtered: %d, ", report.Scope.AppliedScope, filtered)
	}

	fmt.Fprintf(b, "files analyzed: %d, active signals: %s, diagnostics: %d%s\n",
		report.Summary.FilesAnalyzed, activeSignalsCount(report), len(report.Diagnostics), projectDiagnosticsClause(report))
}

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

func renderBaselineSummary(b *strings.Builder, report *codesignal.Report) {
	if report.Scope.Worktree != nil {
		fmt.Fprintf(b, "Repository Baseline for revision %s with working-tree changes (not a diff comparison)\n", report.Scope.Revision)
		renderWorktreeLine(b, report)
	} else {
		fmt.Fprintf(b, "Repository Baseline for revision %s (not a diff comparison)\n", report.Scope.Revision)
	}

	var tracked, analyzed, unanalyzable, unsupported, excluded int
	if report.Coverage != nil {
		tracked = codesignal.Count(report.Coverage.TrackedFilesDiscovered)
		analyzed = codesignal.Count(report.Coverage.FilesAnalyzed)
		unanalyzable = codesignal.Count(report.Coverage.FilesUnanalyzable)
		unsupported = sumCoverageGroups(report.Coverage.Unsupported)
		excluded = sumCoverageGroups(report.Coverage.Excluded)
	}

	fmt.Fprintf(b, "%s: %d, analyzed: %d, unsupported: %d, excluded: %d, unanalyzable: %d, active signals: %s, diagnostics: %d%s\n",
		discoveredLabel(report), tracked, analyzed, unsupported, excluded, unanalyzable, activeSignalsCount(report), len(report.Diagnostics), projectDiagnosticsClause(report))
	renderPolicyDisclosure(b, report)
	renderProjectDiagnosticsLegend(b, report)
}

// activeSignalsCount is the header's total. The Project summary line counts project findings alone, so a report that
// has both kinds names each: the two lines then say why they differ.
func activeSignalsCount(report *codesignal.Report) string {
	total := report.Summary.ActiveSignals
	if report.ProjectSummary == nil || total <= report.ProjectSummary.ActiveChanges {
		return strconv.Itoa(total)
	}
	project := report.ProjectSummary.ActiveChanges
	return fmt.Sprintf("%d (%d file-local, %d project)", total, total-project, project)
}

// projectDiagnosticsClause names the second diagnostic scope: the header's
// diagnostics count covers report.Diagnostics only, while project coverage
// diagnostics print in their own section further down.
func projectDiagnosticsClause(report *codesignal.Report) string {
	if report.ProjectCoverage == nil || len(report.ProjectCoverage.Diagnostics) == 0 {
		return ""
	}
	return fmt.Sprintf(", project diagnostics: %d", len(report.ProjectCoverage.Diagnostics))
}

const topDiagnosticCodes = 3

func renderProjectDiagnosticsLegend(b *strings.Builder, report *codesignal.Report) {
	if projectDiagnosticsClause(report) == "" {
		return
	}
	b.WriteString("project diagnostics: notes the project model recorded while building (e.g. unresolved imports, skipped files, limits); grouped by code under Project coverage below")
	counts := map[string]int{}
	var codes []string
	for _, d := range report.ProjectCoverage.Diagnostics {
		if counts[d.Code] == 0 {
			codes = append(codes, d.Code)
		}
		counts[d.Code]++
	}
	sort.SliceStable(codes, func(i, j int) bool { return counts[codes[i]] > counts[codes[j]] })
	codes = codes[:min(topDiagnosticCodes, len(codes))]
	for i, code := range codes {
		sep := ", "
		if i == 0 {
			sep = ": "
		}
		fmt.Fprintf(b, "%s%s %d", sep, code, counts[code])
	}
	b.WriteString("\n")
}

// discoveredLabel names what the discovered count covers. A --worktree scan
// also discovers untracked and staged new files, so "tracked" alone would
// misstate the number; the committed scan's label is unchanged.
func discoveredLabel(report *codesignal.Report) string {
	if report.Scope.Worktree != nil {
		return "files discovered (tracked and new)"
	}
	return "tracked files discovered"
}

func sumCoverageGroups(groups []codesignal.CoverageGroup) int {
	total := 0
	for _, g := range groups {
		total += g.Count
	}
	return total
}
