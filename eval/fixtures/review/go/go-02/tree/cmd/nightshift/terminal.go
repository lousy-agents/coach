package main

import (
	"fmt"
	"io"
	"strings"

	"example.com/nightshift/internal/domain"
)

const shownLines = 10

// terminal prints one line per job on out, and the end of an unsuccessful job's
// output on diagnostics.
type terminal struct {
	out, diagnostics io.Writer
}

func (t terminal) Report(job, ending string, output []byte) error {
	if _, err := fmt.Fprintf(t.out, "%s: %s\n", job, ending); err != nil {
		return err
	}
	if ending == "ok" {
		return nil
	}
	var text strings.Builder
	for _, line := range domain.LastLines(output, shownLines) {
		fmt.Fprintf(&text, "%s| %s\n", job, line)
	}
	_, err := io.WriteString(t.diagnostics, text.String())
	return err
}
