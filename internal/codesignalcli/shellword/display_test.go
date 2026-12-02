package shellword

import "testing"

type displayRow struct {
	name, in, want string
}

var displayRows = []displayRow{
	{"printable text", "apps/web v1.2.3", "apps/web v1.2.3"},
	{"quotes and backslashes are printable", `a"b\c`, `a"b\c`},
	{"newline", "a\nb", `"a\nb"`},
	{"escape", "a\x1b[2Jb", `"a\x1b[2Jb"`},
	{"NEL", "a\u0085b", `"a\u0085b"`},
	{"bidi control", "a‮b", "\"a\\u202eb\""},
	{"invalid UTF-8", "a\xffb", `"a\xffb"`},
}

func assertDisplay(t *testing.T, row displayRow) {
	t.Helper()
	if got := Display(row.in); got != row.want {
		t.Errorf("Display(%q) = %q, want %q", row.in, got, row.want)
	}
}

func TestDisplayReturnsPrintableTextUnchangedAndEscapesTheRest(t *testing.T) {
	for _, row := range displayRows {
		t.Run(row.name, func(t *testing.T) { assertDisplay(t, row) })
	}
}
