package claudefront_test

import (
	"slices"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
)

type writtenPart struct {
	text, written        string
	listBracket, comment bool
}

func writtenPartsOf(t *testing.T, block string) []writtenPart {
	t.Helper()
	keys, err := claudefront.Read([]byte(block), always)
	if err != nil {
		t.Fatal(err)
	}
	var parts []writtenPart
	keys.Patterns(always, func(pattern claudefront.Pattern) {
		one := pattern.Part
		parts = append(parts, writtenPart{one.Text, block[one.At.Start:one.At.End], one.OpensList || one.ClosesList, one.MayHoldComment})
	})
	return parts
}

var writtenPartsRows = map[string]struct {
	block string
	want  []writtenPart
}{
	"plain text":                         {"paths: src/** , lib/**\n", []writtenPart{{"src/**", "src/**", false, false}, {"lib/**", "lib/**", false, false}}},
	"text in quotes":                     {"paths: \" a, b\"\n", []writtenPart{{"a", "a", false, false}, {"b", "b", false, false}}},
	"text with an escape":                {"paths: \"a\\u0062, c\"\n", []writtenPart{{"ab", `"a\u0062, c"`, false, false}, {"c", `"a\u0062, c"`, false, false}}},
	"text in a block":                    {"paths: |\n  a\n", []writtenPart{{"a", "|\n  a", false, true}}},
	"a list that YAML reads":             {"paths: [a, \"b*\"]\n", []writtenPart{{"a", "a", false, false}, {"b*", "b*", false, false}}},
	"text that needed quotes":            {"paths: **/*.ts # x\n", []writtenPart{{"**/*.ts # x", "**/*.ts # x", false, true}}},
	"a list that needed quotes":          {"paths: [*a, *b, *c]\n", []writtenPart{{"[*a", "[*a", true, true}, {"*b", "*b", false, true}, {"*c]", "*c]", true, true}}},
	"such a list with a comment":         {"paths: [*a, *b] # x\n", []writtenPart{{"[*a", "[*a", true, true}, {"*b] # x", "*b] # x", true, true}}},
	"such a list left open":              {"paths: [*a, *b\n", []writtenPart{{"[*a", "[*a", true, true}, {"*b", "*b", false, true}}},
	"such a list with a # in its name":   {"paths: [*a]#x\n", []writtenPart{{"[*a]#x", "[*a]#x", false, true}}},
	"such a list with text after it":     {"paths: [*a], *b\n", []writtenPart{{"[*a]", "[*a]", false, true}, {"*b", "*b", false, true}}},
	"such a list with an escape in it":   {"paths: [*a\\], *b]\n", []writtenPart{{"[*a\\]", "[*a\\]", true, true}, {"*b]", "*b]", true, true}}},
	"a list whose first item is a class": {"paths: [ [Rr]*.md, *b]\n", []writtenPart{{"[ [Rr]*.md", "[ [Rr]*.md", false, true}, {"*b]", "*b]", true, true}}},
	"a class":                            {"paths: [Rr]*.md\n", []writtenPart{{"[Rr]*.md", "[Rr]*.md", false, true}}},
	"a class that closes twice":          {"paths: [Rr]]*.md\n", []writtenPart{{"[Rr]]*.md", "[Rr]]*.md", false, true}}},
}

func TestPatternsSayHowTheyAreWritten(t *testing.T) {
	for name, row := range writtenPartsRows {
		if got := writtenPartsOf(t, row.block); !slices.Equal(got, row.want) {
			t.Errorf("%s: got %+v, want %+v", name, got, row.want)
		}
	}
}
