package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// coverageSides says which sides of the project analysis the first screen reports as incomplete: the head, the base,
// both, or neither. A diff's base side can be incomplete while the head side is complete, and the base's own causes
// are named apart from the head's.
type coverageSides struct{ head, base bool }

func incompleteSides(report *codesignal.Report) coverageSides {
	if report.ProjectCoverage == nil {
		return coverageSides{}
	}
	baseIncomplete := (codesignal.BaseProjectCoverageIncomplete(report.Diagnostics) || baseCoverageCarriedIncomplete(report)) && report.Scope.Base != ""
	switch {
	case !projectCoverageIncomplete(report):
		return coverageSides{}
	case report.ProjectCoverage.Complete && baseIncomplete:
		return coverageSides{base: true}
	}
	return coverageSides{head: true, base: baseIncomplete}
}

// IncompleteCauses are the causes of an incomplete scan, as the text report words them after "cause:", in its order
// (the head's, then the base's, each of the base's led by "base <revision>: " since the text names the side on the line
// above them), and all of them where the first screen names only the first few. When project
// coverage names none and the scan is incomplete for another reason, such as a working tree that could not be read,
// the cause is the first diagnostic that made it so, as "kind: message". A complete scan has none, and the list is empty, never absent.
func IncompleteCauses(report *codesignal.Report) []string {
	sides := incompleteSides(report)
	var causes []string
	if sides.head {
		causes = append(causes, projectCoverageCauses(report)...)
	}
	if sides.base {
		for _, cause := range baseCoverageCauses(report) {
			causes = append(causes, fmt.Sprintf("base %s: %s", shortRevision(report.Scope.Base), cause))
		}
	}
	if unread := codesignal.UnreadSourcePaths(report); len(unread) > 0 {
		causes = append(causes, "source not analyzed: "+strings.Join(unread, ", "))
	}
	if len(causes) > 0 || !codesignal.RequiredCoverageIncomplete(report) {
		return causes
	}
	for _, diagnostic := range codesignal.RequiredCoverageDiagnostics(report) {
		causes = append(causes, fmt.Sprintf("%s: %s", diagnostic.Kind, diagnostic.Message))
	}
	return causes
}
