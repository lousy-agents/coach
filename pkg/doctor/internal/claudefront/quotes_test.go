package claudefront_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// broken is a line that keeps the block it is in from being YAML, until its value is put in quotes.
const broken = "x: a: b\n"

func TestReadPutsQuotesAroundValuesWhenTheYAMLDoesNotParse(t *testing.T) {
	for _, row := range []struct {
		name, block string
		want        []string
	}{
		{"a star first", "see: **/*.js\n", []string{"**/*.js"}},
		{"with a backslash and quotes in it", `see: *\"a` + "\n", []string{`*\"a`}},
		{"a tab before the key of a mapping, its value as it is", broken + "k:\n\tsee: &a b\nsee: b*\n", []string{"b*"}},
		{"a tab before the key", broken + "k:\n\tsee: a\nsee: b*\n", []string{"b*"}},
		{"letters of either case, a dash and an underscore in keys", "A: a: b\nZ: a: b\na: a: b\nz: a: b\n_: a: b\n-: a: b\nsee: x\n", []string{"x"}},
		{"a literal block with no special character on its key's line", broken + "see:\n  a\n", []string{"a"}},
		{"a list in brackets as it is", broken + "see: [a*, \"b\"]\n", []string{"a*", "b"}},
		{"a literal block below a key, line end included", broken + "see:\n- |\n  a*\n", []string{"a*\n"}},
		{"a list left open", broken + "see: [a, b\n", []string{"[a, b"}},
		{"quotes with text behind", broken + "see: \"a\" # c*\n", []string{"a"}},
		{"quotes with more than a comment behind", broken + "see: \"a\" b*\n", []string{`"a" b*`}},
	} {
		if got := textsOf(t, row.block); !slices.Equal(got, row.want) {
			t.Errorf("%s: got %q, want %q", row.name, got, row.want)
		}
	}
}

// textsOf returns the texts of the key see, and checks that each stands in block where Strings says.
func textsOf(t *testing.T, block string) []string {
	t.Helper()
	keys, err := claudefront.Read([]byte(block), always)
	if err != nil {
		t.Errorf("%q: got error %v", block, err)
		return nil
	}
	var got []string
	keys.Strings("see", func(text string, at yamlblock.Span) bool {
		got = append(got, text)
		if written := block[at.Start:at.End]; strings.Trim(written, `"`) != text && written != text && written[0] != '|' {
			t.Errorf("%q: %q is placed at %q", block, text, written)
		}
		return true
	})
	return got
}

func TestReadGivesUpOverAMergeKeyOnlyWhereQuotesGoOnALineThatEndsInCRLF(t *testing.T) {
	for block, gaveUp := range map[string]bool{
		"<<: {q: 1}\nx: a: b\r\n": true, "x: a: b\n<<: {q: 1}\r\n": false, "x: a: b\n<<: {q: 1}\nl: [a, b]\r\n": false, "k:\r\n\t- a\r\n<<: {q: 1}\r\n": false,
	} {
		_, err := claudefront.Read([]byte(block+"see: a.js\n"), always)
		if errors.Is(err, yamlblock.ErrSyntax) != gaveUp {
			t.Errorf("%q: got error %v", block, err)
		}
	}
}

func TestReadPutsNoQuotesAroundAListThatIsTooDeepToRead(t *testing.T) {
	deep := strings.Repeat("[", 17) + "a" + strings.Repeat("]", 17)
	if _, err := claudefront.Read([]byte(broken+"see: "+deep+"\n"), always); !errors.Is(err, yamlblock.ErrTooDeep) {
		t.Errorf("got error %v", err)
	}
}

func TestReadLeavesTheLineOfALiteralBlockWithItsLineEnd(t *testing.T) {
	if _, err := claudefront.Read([]byte(broken+"see: |\n  a\n"), always); !errors.Is(err, yamlblock.ErrSyntax) {
		t.Errorf("got error %v", err)
	}
}

func TestReadGivesUpOverSomeLinesThatEndInCRLF(t *testing.T) {
	for line, gaveUp := range map[string]bool{
		"y: **/*.ts": false, "y: src/**": false, "y: a & b": false, "y: a: b c": false, "y: {a}*.b": false, "y: [a, \"b\"]\u00a0": false,
		"y: 'a' b*": true, "y: \"a\" b*": true, "y: > a*": true, "y: 5 # *": true, "y: &a*": true, "y: !a*": true, "y: {a: b}": true,
		"k:\r\n  <<: a": true, "\"<<\" : a": true, "# << \u00a0: a": true, "y: a << b": false, "y: <<": false, "<<x: a": false, "y: <<<": false, "y: <<<: a": true,
		"y: a: b": false, "y: *a.9": false, "y: {a b: c: d}": false, "y: [a: b*]": false, "y: \"a*\"": false,
		"<<: {q: 1}": true, "y: *a0": true, "y: *a9": true, "y: *a, b": true, "y: {}} # c": true, "y: {a: b": true, "y: a* # c": true,
		"y: |x*": true, "y: !t a*": true, "y: &t a*": true, "y: [&a b, *a]": true, "y: [*a]": false, "y: [a* ": true,
	} {
		block := "x: b: c\r\n" + line + "\r\nsee: a.js\r\n"
		_, err := claudefront.Read([]byte(block), always)
		if errors.Is(err, yamlblock.ErrSyntax) != gaveUp {
			t.Errorf("%q: got error %v", line, err)
		}
	}
}
