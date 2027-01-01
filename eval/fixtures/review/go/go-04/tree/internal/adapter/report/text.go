// Package report writes the findings of an audit.
package report

import (
	"bytes"
	"fmt"
	"io"

	"example.com/ledgerline/internal/domain"
)

// WriteText writes one line for each problem and skipped file, and a last line
// with the counts.
func WriteText(w io.Writer, findings domain.Findings) error {
	var text bytes.Buffer
	for _, problem := range findings.Problems {
		fmt.Fprintf(&text, "%s: %s: %s: %s\n", position(problem), problem.Severity, problem.Rule, problem.Message)
	}
	for _, skipped := range findings.Skipped {
		fmt.Fprintf(&text, "%s: skipped: %s\n", skipped.File, skipped.Reason)
	}
	fmt.Fprintf(&text, "invoices: %d, errors: %d, warnings: %d, skipped: %d\n", findings.Invoices,
		findings.Count(domain.SeverityError), findings.Count(domain.SeverityWarning), len(findings.Skipped))
	_, err := w.Write(text.Bytes())
	return err
}

func position(problem domain.Problem) string {
	if problem.Line == 0 {
		return problem.File
	}
	return fmt.Sprintf("%s:%d", problem.File, problem.Line)
}
