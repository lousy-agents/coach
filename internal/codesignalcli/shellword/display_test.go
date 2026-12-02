package shellword

import "testing"

func TestDisplayReturnsPrintableTextUnchangedAndEscapesTheRest(t *testing.T) {
	rows := []struct {
		name, in, want string
	}{
		{"printable text", "apps/web v1.2.3", "apps/web v1.2.3"},
		{"quotes and backslashes are printable", `a"b\c`, `a"b\c`},
		{"newline", "a\nb", `"a\nb"`},
		{"escape", "a\x1b[2Jb", `"a\x1b[2Jb"`},
		{"NEL", "a\u0085b", `"a\u0085b"`},
		{"bidi control", "a\u202eb", "\"a\\u202eb\""},
		{"invalid UTF-8", "a\xffb", `"a\xffb"`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if got := Display(row.in); got != row.want {
				t.Errorf("Display(%q) = %q, want %q", row.in, got, row.want)
			}
		})
	}
}
