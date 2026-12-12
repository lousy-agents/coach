package render

import (
	"fmt"
	"sort"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const syntaxErrorsKind = "syntax_errors"

// maxNamedParseFailures is how many files the clause names before it counts the rest, so a diff of many broken files stays
// one readable line.
const maxNamedParseFailures = 3

// parseFailureClause names the changed supported files that Coach could not parse, and says each was analyzed only in part. A
// file that did not parse is no unanalyzed path (the summary does not count it), so without this clause the verdict could only
// say "additional diagnostics were recorded". Only the head's own diagnostic counts: the base revision's is a fact about the
// base, and a change that fixes the file is not one that left it unparsed.
func parseFailureClause(diagnostics []codesignal.Diagnostic) string {
	paths := parseFailurePaths(diagnostics)
	if len(paths) == 0 {
		return ""
	}
	if len(paths) == 1 {
		return fmt.Sprintf("1 file could not be parsed and was analyzed only in part (%s)", terminalText(paths[0]))
	}
	named := paths
	if len(named) > maxNamedParseFailures {
		named = named[:maxNamedParseFailures]
	}
	list := terminalList(named, ", ")
	if more := len(paths) - len(named); more > 0 {
		list = fmt.Sprintf("%s and %d more", list, more)
	}
	return fmt.Sprintf("%d files could not be parsed and were analyzed only in part (%s)", len(paths), list)
}

func parseFailurePaths(diagnostics []codesignal.Diagnostic) []string {
	seen := map[string]bool{}
	var paths []string
	for _, d := range diagnostics {
		if d.Kind != syntaxErrorsKind || d.Path == "" || seen[d.Path] {
			continue
		}
		seen[d.Path] = true
		paths = append(paths, d.Path)
	}
	sort.Strings(paths)
	return paths
}

// fileReadCauseClauses are the causes that name what the scan could not read in a changed file: a file that did not parse, then
// the imports layer rules could not place.
func fileReadCauseClauses(diagnostics []codesignal.Diagnostic) []string {
	var clauses []string
	if clause := parseFailureClause(diagnostics); clause != "" {
		clauses = append(clauses, clause)
	}
	return append(clauses, unplacedImportClauses(diagnostics)...)
}
