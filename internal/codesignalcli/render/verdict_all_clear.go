package render

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

func keepUnqualifiedAllClear(report *codesignal.Report, files unanalyzedFiles, incompleteProject bool) bool {
	if incompleteProject || files.qualifiesVerdict() {
		return false
	}
	return len(report.Diagnostics) == 0 || onlyInformationalDiagnostics(report.Diagnostics)
}

// onlyInformationalDiagnostics is a closed list: a diagnostic kind it does not
// name qualifies the verdict, so a new kind never silently reads as an
// all-clear. The not-evaluated count is informational because a package or a
// non-source file cannot match a path-prefix layer. It also counts an alias the
// sidecar does not follow (see docs/cli-codesignal.md), which can hide a
// forbidden edge; that gap is documented rather than qualifying every verdict
// of a project that uses such an alias. A file in a language Coach does not analyse is informational too: nothing that
// should have been analysed was skipped.
func onlyInformationalDiagnostics(diagnostics []codesignal.Diagnostic) bool {
	if len(diagnostics) == 0 {
		return false
	}
	for _, d := range diagnostics {
		switch {
		case d.Kind == codesignal.DiagKindWorktreeNotClean, d.Kind == codesignal.DiagKindWorktreeReportReflectsCommittedHEAD:
		case d.Kind == codesignal.DiagKindWorktreeScanIncomplete && !d.QualifiesVerdict():
		case strings.TrimPrefix(d.Kind, "base_") == codesignal.DiagKindProjectExternalImportsNotEvaluated:
		case strings.TrimPrefix(d.Kind, "base_") == "unsupported_language":
		default:
			return false
		}
	}
	return true
}
