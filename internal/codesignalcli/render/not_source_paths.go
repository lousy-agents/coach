package render

import (
	"fmt"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const unsupportedLanguageKind = "unsupported_language"

// notSourcePathCount counts the changed paths whose only diagnostic is that their language is not one Coach analyses. Such a
// path is not an incompleteness: nothing Coach should have analysed was skipped.
func notSourcePathCount(report *codesignal.Report) int {
	onlyUnsupported := map[string]bool{}
	for _, d := range report.Diagnostics {
		if d.Path == "" {
			continue
		}
		if seen, ok := onlyUnsupported[d.Path]; ok && !seen {
			continue
		}
		onlyUnsupported[d.Path] = d.Kind == unsupportedLanguageKind
	}
	count := 0
	for _, only := range onlyUnsupported {
		if only {
			count++
		}
	}
	return count
}

// unanalyzedSourceCount is the paths Coach should have analysed and did not.
func unanalyzedSourceCount(report *codesignal.Report) int {
	return report.Summary.FilesUnanalyzed - notSourcePathCount(report)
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
