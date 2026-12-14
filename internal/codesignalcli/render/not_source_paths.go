package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const unsupportedLanguageKind = "unsupported_language"

func notSourcePathCount(report *codesignal.Report) int { return codesignal.NotInScopePathCount(report) }

func unanalyzedSourceCount(report *codesignal.Report) int {
	return codesignal.UnanalyzedSourceCount(report)
}

func notSourceClause(report *codesignal.Report) string {
	n := notSourcePathCount(report)
	switch n {
	case 0:
		return ""
	case 1:
		return "1 changed path is not source Coach analyses"
	}
	return fmt.Sprintf("%d changed paths are not source Coach analyses", n)
}

// withNotSourceNote appends the note to a verdict lead that is an all-clear, so the reader sees what the scan left out
// without the verdict calling it incomplete.
func withNotSourceNote(lead string, report *codesignal.Report) string {
	if note := notSourceClause(report); note != "" {
		return lead + "; " + note
	}
	return lead
}

// notSourceSentence is the note as a sentence of its own, after an incomplete verdict that names the genuine cause.
func notSourceSentence(report *codesignal.Report) string {
	if note := notSourceClause(report); note != "" {
		return " " + note + "."
	}
	return ""
}

// unqualifiedAllClearLead is the lead of a verdict with no cause to qualify it. When every changed path is one Coach does not
// analyse, "No active CodeSignal findings" would read as a clean bill for code nobody read, so the lead says what changed.
func unqualifiedAllClearLead(report *codesignal.Report) string {
	if report.Summary.FilesAnalyzed == 0 && notSourcePathCount(report) > 0 {
		return "Nothing Coach analyses changed: " + notSourceClause(report)
	}
	return withNotSourceNote(noActiveFindingsLead(report), report)
}

// nothingAnalysedLead leads a diff whose every changed path is in a language Coach does not analyse, some of them source
// code. It keeps the scope-first headline but names the unread source, so the sentence is never read as a clean bill;
// --fail-on-incomplete-coverage still exits 3 for that source.
func nothingAnalysedLead(report *codesignal.Report) string {
	n := notSourcePathCount(report) + unanalyzedSourceCount(report)
	clause := "1 changed path is not source Coach analyses"
	if n > 1 {
		clause = fmt.Sprintf("%d changed paths are not source Coach analyses", n)
	}
	return "Nothing Coach analyses changed: " + clause + ". Source in a language Coach does not read was not analyzed: " + strings.Join(codesignal.UnreadSourcePaths(report), ", ")
}

func isNothingAnalysedUnreadSource(report *codesignal.Report, incompleteProject bool) bool {
	return !incompleteProject && report.Summary.FilesAnalyzed == 0 && unanalyzedSourceCount(report) > 0 &&
		len(codesignal.UnreadSourcePaths(report)) == unanalyzedSourceCount(report) &&
		onlyInformationalDiagnostics(report.Diagnostics)
}
