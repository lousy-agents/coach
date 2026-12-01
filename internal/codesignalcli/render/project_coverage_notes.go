package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// writeTestSourcesNotes says on the first screen what the production scope left out of the test files, whether the head is
// complete or not: the notes are informational and never a cause, so an incomplete head carries them after its causes.
func writeTestSourcesNotes(b *strings.Builder, report *codesignal.Report) {
	writeTestSourcesNote(b, report)
	writeListedJavaScriptTestNote(b, report)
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
