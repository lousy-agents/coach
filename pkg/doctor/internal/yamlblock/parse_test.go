package yamlblock_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

func TestParseRefuses(t *testing.T) {
	nested := func(depth int) string { return "x: " + strings.Repeat("[", depth) + strings.Repeat("]", depth) + "\n" }
	for _, row := range []struct {
		name, block string
		want        error
	}{
		{"nothing", "", yamlblock.ErrNotMapping},
		{"a comment", "# c\n", yamlblock.ErrNotMapping},
		{"text", "a\n", yamlblock.ErrNotMapping},
		{"a list", "- a: b\n", yamlblock.ErrNotMapping},
		{"two documents", "a: b\n---\nc: d\n", yamlblock.ErrNotMapping},
		{"a second document with nothing in it", "a: b\n---\n", yamlblock.ErrNotMapping},
		{"the end of a document first", "...\na: b\n", yamlblock.ErrNotMapping},
		{"a comment and the end of a document first", "# c\n\n... # d\na: b\n", yamlblock.ErrNotMapping},
		{"the end of a document and a tab first", "...\t\na: b\n", yamlblock.ErrNotMapping},
		{"the end of a document last", "a: b\n...\n# c\n", nil},
		{"dots that start a key", "...x: b\n", nil},
		{"four dots", ".... : b\n", nil},
		{"dashes first", "---\na: b\n", nil},
		{"an alias inside what it names", "a: &a {b: *a}\n", yamlblock.ErrNotMapping},
		{"an alias inside the list it names", "a: &a [[*a]]\n", yamlblock.ErrNotMapping},
		{"an alias beside what it names", "a: &a [b]\nc: [*a, {d: *a}]\n", nil},
		{"an alias of nothing", "a: *b\n", yamlblock.ErrSyntax},
		{"NUL", "a: \x00\n", yamlblock.ErrSyntax},
		{"a character this package puts in for others", "a: \U0010f700\n", yamlblock.ErrUnsupported},
		{"NUL first", "\x00a: b\n", yamlblock.ErrSyntax},
		{"a comma first", ",a: b\n", yamlblock.ErrLeadingComma},
		{"a comma that starts a value", "a: ,b\n", yamlblock.ErrLeadingComma},
		{"a comma that starts a value after a tab", "a:\t,b\n", yamlblock.ErrLeadingComma},
		{"a comma that starts an item", "a:\n  - ,b\n", yamlblock.ErrLeadingComma},
		{"a comma that starts a line", "a: b\n  ,c: d\n", yamlblock.ErrLeadingComma},
		{"a comma that starts a line, CR alone", "a: \"b\" c\r,d: e\r", yamlblock.ErrLeadingComma},
		{"a comma that starts a key after a question mark", "a: ? , b\n", yamlblock.ErrLeadingComma},
		{"a comma right after a question mark", "a: ?,b: \"c\" d\n", yamlblock.ErrSyntax},
		{"a comma right after a dash", "a: -,b: \"c\" d\n", yamlblock.ErrSyntax},
		{"a comma inside other text that does not parse", "a: b,c: d\n", yamlblock.ErrSyntax},
		{"a comma right after a colon", "a: b:,c: d\n", yamlblock.ErrSyntax},
		{"lists in brackets nested as deep as they may", nested(16), nil},
		{"lists in brackets nested deeper", nested(17), yamlblock.ErrTooDeep},
		{"list items nested as deep as they may", "x:\n  " + strings.Repeat("- ", 999) + "a\n", nil},
		{"list items nested deeper", "x:\n  " + strings.Repeat("- ", 1000) + "a\n", yamlblock.ErrTooDeep},
		{"a line in quotes at the margin", "a: \"b\nc\"\n", yamlblock.ErrSyntax},
		{"a blank line in quotes", "a: \"b\n\n  c\"\n", nil},
		{"a line in quotes as deep as its mapping's keys", "x: &a\n  b: \"c\n  d\"\n", yamlblock.ErrSyntax},
		{"a line in quotes deeper than its mapping's keys, below a tag", "x: !!map\n  b: \"c\n   d\"\n", nil},
		{"a line in quotes as deep as a mapping in a list", "x:\n  - b: \"c\n    d\"\n", yamlblock.ErrSyntax},
		{"an item at the margin", "x: [a,\nb]\n", yamlblock.ErrSyntax},
		{"an item behind a comma at the margin, above a deeper line", "x: [a\n, b\n      ]\n", nil},
		{"a value at the margin, in braces", "x: {a:\n1}\n", yamlblock.ErrSyntax},
		{"an item on a line of its own, deeper", "x: [a,\n b]\n", nil},
	} {
		if _, err := yamlblock.Parse([]byte(row.block), always); !errors.Is(err, row.want) || row.want == nil && err != nil {
			t.Errorf("%s: got %v, want %v", row.name, err, row.want)
		}
	}
}

// No block is known to make the parser panic, so the function it calls while it reads does here.
func TestParseEndsWhenTheParserPanics(t *testing.T) {
	if _, err := yamlblock.Parse([]byte("a: b\n"), func() bool { panic("in the parser") }); !errors.Is(err, yamlblock.ErrUnsupported) {
		t.Errorf("got error %v", err)
	}
}

func TestParseStopsAtTheFirstTickThatSaysSo(t *testing.T) {
	block := []byte(strings.Repeat("k: [a, b]\n", 300))
	total := 0
	if _, err := yamlblock.Parse(block, func() bool { total++; return true }); err != nil {
		t.Fatal(err)
	}
	if least := len(block)/4 + 300; total < least {
		t.Errorf("got %d ticks for %d bytes and 300 lists, want %d or more", total, len(block), least)
	}
	for stopAt := 1; stopAt <= total; stopAt += 97 {
		count := 0
		_, err := yamlblock.Parse(block, func() bool { count++; return count < stopAt })
		if !errors.Is(err, yamlblock.ErrStopped) || count != stopAt {
			t.Errorf("stopped at tick %d: got %v after %d ticks", stopAt, err, count)
		}
	}
}

// The parser ends a line at some of these characters or refuses them, and Bun's takes them all for text.
func TestParseKeepsCharactersThatOtherParsersDoNot(t *testing.T) {
	for _, text := range []string{"\x01", "\x1f", "\x7f", "\u0080", "\u0085", "\u009f", "\u2028", "\u2029", "\ufeff", "\ufffe", "\uffff", "\U0010f6ff", "\U0010f80f", "é", "😀"} {
		checkText(t, "y: 1\nx: \"a"+text+"b\"\nz: 2\n", "a"+text+"b")
		checkText(t, "y: 1\nx: a"+text+"b\nz: 2\n", "a"+text+"b")
		checkText(t, "x: a"+text+"b\r", "a"+text+"b")
	}
	checkText(t, "x: a\xffb\xe2\x82\n", "a\ufffdb\ufffd\ufffd")
}

func checkText(t *testing.T, block, want string) {
	t.Helper()
	value, found := parse(t, block).Value("x")
	if got, _ := value.Text(); !found || got != want {
		t.Errorf("%q: got %q, want %q", block, got, want)
	}
}
