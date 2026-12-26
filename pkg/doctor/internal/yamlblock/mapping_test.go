package yamlblock_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

func parse(t *testing.T, block string) yamlblock.Mapping {
	t.Helper()
	mapping, err := yamlblock.Parse([]byte(block), always)
	if err != nil {
		t.Fatalf("%q: got error %v", block, err)
	}
	return mapping
}

func TestValueOfAKeyThatIsMerged(t *testing.T) {
	for _, row := range []struct{ block, want string }{
		{"x: &a {paths: a}\npaths: b\n<<: *a\n", "b"},
		{"<<: {paths: a}\npaths: b\n", "b"},
		{"x: &a {paths: a}\n<<: *a\n", "a"},
		{"<<: [{q: 1}, {paths: a}, {paths: b}]\n", "a"},
		{"<<: [a, {paths: b}]\n", "b"},
		{"<<: {q: 1}\n<<: {paths: b}\n", "b"},
		{"<<: {paths: a}\n<<: {paths: b}\n", "a"},
		{"<<: {<<: {paths: a}}\n", "a"},
		{"x: &a {paths: a}\ny: &b [*a]\n<<: *b\n", "a"},
		{"x: &a {q: 1}\n<<: [*a, *a, {paths: b}]\n", "b"},
		{"x: &k paths\n*k : a\n", "a"},
		{"paths: a\npaths: b\n", "b"},
		{"<<: a\n", ""},
		{"<<: [[paths, b]]\n", ""},
		{"x: {paths: a}\n", ""},
		{"{paths: 1}: b\n", ""},
	} {
		value, found := parse(t, row.block).Value("paths")
		text := ""
		if found {
			text, _ = value.Text()
		}
		if text != row.want || found != (row.want != "") {
			t.Errorf("%q: got %q, %t, want %q", row.block, text, found, row.want)
		}
	}
}

// Without a memory of what was looked through, this would look through 10 to the power of 12 mappings.
func TestValueLooksThroughEachMergedMappingOnce(t *testing.T) {
	block := "m0: &m0 {q: 1}\n"
	for i := range 12 {
		block += fmt.Sprintf("m%d: &m%d {<<: [%s]}\n", i+1, i+1, strings.Repeat(fmt.Sprintf("*m%d, ", i), 10))
	}

	if _, found := parse(t, block+"<<: *m12\n").Value("paths"); found {
		t.Error("got a value")
	}
}

func TestMappingSaysWhetherAKeyIsRepeated(t *testing.T) {
	for block, want := range map[string]bool{"a: 1\nb: 2\n": false, "a: 1\nb: 2\na: 3\n": true, "a: 1\n\"a\": 2\n": true, "a: {b: 1}\nb: 2\n": false, "[a]: 1\n[b]: 2\n": false, "? {a: b}\n: 1\n? [c]\n: 2\n": false} {
		if got := parse(t, block).HasRepeatedKey(); got != want {
			t.Errorf("%q: got %t, want %t", block, got, want)
		}
	}
}

func TestMappingCountsAliases(t *testing.T) {
	for block, want := range map[string]int{"a: b\n": 0, "a: &a b\n": 0, "a: &a b\nc: *a\nd: [*a, {e: *a}]\n": 3} {
		if got := parse(t, block).Aliases; got != want {
			t.Errorf("%q: got %d, want %d", block, got, want)
		}
	}
}
