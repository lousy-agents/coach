package render

import (
	"strconv"
	"strings"
	"testing"
)

// repositoryForgedValue is free text a repository message can carry: a newline, a carriage return and an escape, with a
// second line that would read as a report line of its own if it were printed at its owner's column.
const repositoryForgedValue = "apps\n\rFORGED\x1b[2Jx"

// TestRepositoryValueIsEscapedWhereTheReportPrintsIt checks each identifier-like surface against the escaped form of the
// hostile value, and each free-text surface against the no-forged-line property.
func TestRepositoryValueIsEscapedWhereTheReportPrintsIt(t *testing.T) {
	for _, row := range repositoryValueRows() {
		t.Run(row.surface, func(t *testing.T) { checkRepositoryValueRow(t, row) })
	}
}

func checkRepositoryValueRow(t *testing.T, row repositoryValueRow) {
	t.Helper()
	if row.freeText {
		checkFreeTextLayout(t, row)
		return
	}
	checkIdentifierEscaped(t, row)
}

func checkIdentifierEscaped(t *testing.T, row repositoryValueRow) {
	t.Helper()
	quoted := strconv.Quote(repositoryHostileValue)
	escaped := quoted[1 : len(quoted)-1]
	var b strings.Builder
	row.print(&b, repositoryHostileValue)
	got := b.String()
	if strings.Contains(got, "\x1b") {
		t.Errorf("a raw escape byte reached the text output:\n%q", got)
	}
	if strings.Contains(got, "apps\n") {
		t.Errorf("the value's newline reached the text output unescaped:\n%q", got)
	}
	if !strings.Contains(got, escaped) {
		t.Errorf("want the value in Go syntax, containing %s; got:\n%q", escaped, got)
	}
}

// checkFreeTextLayout fails when a continuation of repository text starts at its owner's column or shallower, where it
// would read as a report line Coach printed, or when a carriage return, an escape or a NEL reaches the output.
func checkFreeTextLayout(t *testing.T, row repositoryValueRow) {
	t.Helper()
	var b strings.Builder
	row.print(&b, repositoryForgedValue)
	got := b.String()
	if strings.ContainsAny(got, "\r\x1b\u0085") {
		t.Errorf("a raw carriage return, escape or NEL reached the text output:\n%q", got)
	}
	lines := strings.Split(got, "\n")
	owner, forged := indexLineContaining(lines, "apps"), indexLineContaining(lines, "FORGED")
	if owner < 0 || forged < 0 {
		t.Errorf("the free text's first line or its continuation is missing:\n%q", got)
		return
	}
	if indentWidth(lines[forged]) <= indentWidth(lines[owner]) {
		t.Errorf("a continuation of repository text starts at its owner's column, where it reads as a report line:\n%q", got)
	}
}

func indexLineContaining(lines []string, text string) int {
	for i, line := range lines {
		if strings.Contains(line, text) {
			return i
		}
	}
	return -1
}

func indentWidth(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}
