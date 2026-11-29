package evalmanifest

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// basisPattern accepts what a person can open and read: a Markdown document under docs/ (with an optional anchor), or an
// issue, each optionally followed by words. A run, a report, a census record or a source file of Coach is not a definition.
var basisPattern = regexp.MustCompile(`^(docs/[A-Za-z0-9_./-]+\.md(#[A-Za-z0-9_-]+)?|#[0-9]+)(\s.*)?$`)

// basisProblems requires a basis of a row that asserts on a finding, and judges its format.
func (r Row) basisProblems(name string, asserted []string) []Problem {
	if r.Basis == "" {
		return []Problem{{Row: name, Field: "basis", Message: fmt.Sprintf("%s needs a basis: the published definition it is derived from, never Coach's output", strings.Join(asserted, ", "))}}
	}
	return r.basisFormatProblems(name)
}

func (r Row) basisFormatProblems(name string) []Problem {
	if r.Basis == "" {
		return nil
	}
	if strings.ContainsAny(r.Basis, "\r\n") {
		return []Problem{{Row: name, Field: "basis", Message: "a basis is one line: a pointer to a published definition, and words after it"}}
	}
	if !basisPattern.MatchString(r.Basis) || climbsOutOfDocs(r.Basis) {
		return []Problem{{Row: name, Field: "basis", Message: fmt.Sprintf("%q does not point at a published definition: use a docs/ Markdown path (with an optional #anchor, and no .. segment) or an issue (#N)", r.Basis)}}
	}
	return nil
}

// climbsOutOfDocs reports whether the docs/ path that starts a basis has a .. segment, which names a file outside docs.
func climbsOutOfDocs(basis string) bool {
	pointer, _, _ := strings.Cut(basis, " ")
	pointer, _, _ = strings.Cut(pointer, "#")
	return slices.Contains(strings.Split(pointer, "/"), "..")
}
