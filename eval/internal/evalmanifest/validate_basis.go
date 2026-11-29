package evalmanifest

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// basisPattern accepts exactly one pointer to what a person can open and read: a Markdown document under docs/ with an
// optional anchor, or an issue, and nothing before or after it. Words beside it are where "copied from a run" would be
// written. A run, a report, a census record or a source file of Coach is not a definition.
var basisPattern = regexp.MustCompile(`^(docs/[A-Za-z0-9_./-]+\.md(#[A-Za-z0-9_-]+)?|#[0-9]+)$`)

// basisProblems requires a basis of a row that asserts on a finding, and judges its format.
func (r Row) basisProblems(name string, asserted []string) []Problem {
	if r.Basis == "" {
		return []Problem{{Row: name, Field: "basis", Message: fmt.Sprintf("%s needs a basis: the published definition it is derived from, never Coach's output", strings.Join(asserted, ", "))}}
	}
	return r.basisFormatProblems(name)
}

func (r Row) basisFormatProblems(name string) []Problem {
	if r.Basis == "" || (basisPattern.MatchString(r.Basis) && !climbsOutOfDocs(r.Basis)) {
		return nil
	}
	return []Problem{{Row: name, Field: "basis", Message: fmt.Sprintf("%q is not exactly one pointer to a published definition: use a docs/ Markdown path (with an optional #anchor, and no .. segment) or an issue (#N), and no words", r.Basis)}}
}

// climbsOutOfDocs reports whether the docs/ path of a basis has a .. segment, which names a file outside docs.
func climbsOutOfDocs(basis string) bool {
	path, _, _ := strings.Cut(basis, "#")
	return slices.Contains(strings.Split(path, "/"), "..")
}
