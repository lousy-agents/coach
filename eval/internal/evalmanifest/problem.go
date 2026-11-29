package evalmanifest

import (
	"fmt"
	"strings"
)

// Problem is one reason a manifest is not valid: the row it is about (its row_id, or its position when it has none),
// the field, and what is wrong. A manifest-level problem has no row.
type Problem struct {
	Row     string
	Field   string
	Message string
}

func (p Problem) String() string {
	if p.Row == "" {
		return fmt.Sprintf("%s: %s", p.Field, p.Message)
	}
	return fmt.Sprintf("row %s, %s: %s", p.Row, p.Field, p.Message)
}

// ValidationError is every problem found in a manifest.
type ValidationError struct {
	Problems []Problem
}

func (e *ValidationError) Error() string {
	lines := make([]string, len(e.Problems))
	for i, problem := range e.Problems {
		lines[i] = problem.String()
	}
	return fmt.Sprintf("manifest is not valid (%d problems):\n%s", len(lines), strings.Join(lines, "\n"))
}
