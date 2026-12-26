package vscodefront_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"
)

func readApplyTo(t *testing.T, header string) vscodefront.Entry {
	t.Helper()
	entries, err := vscodefront.Read([]byte(header), vscodefront.Keys{WithoutItems: []string{"applyTo"}}, always)
	if err != nil || len(entries) != 1 {
		t.Fatalf("%.60q: got %d entries, error %v", header, len(entries), err)
	}
	return entries[0]
}

func TestReadKeepsTheItemsOfAListOnlyWhenAsked(t *testing.T) {
	entry := readApplyTo(t, "see: [c]\napplyTo: [a, b]\n")

	if entry.Kind != vscodefront.List || entry.Items != nil {
		t.Errorf("got kind %d, items %v", entry.Kind, entry.Items)
	}
}

func TestReadLeavesTheHeaderAsItIs(t *testing.T) {
	for _, header := range []string{"applyTo: a\n  b\n\n  c\n", "applyTo: {x: a\n  b\n\n  c}\n", "see: [a\n  b, c]\napplyTo: d\n"} {
		block := []byte(header)
		if _, err := vscodefront.Read(block, keysRead, always); err != nil || string(block) != header {
			t.Errorf("%q: became %q, error %v", header, block, err)
		}
	}
}

func TestReadReadsLongTextWhole(t *testing.T) {
	long := strings.Repeat("a,b", 1000)
	for header, want := range map[string]string{
		"applyTo: " + long + "\n":                                  long,
		"applyTo: \"" + long + "\"\n":                              long,
		"applyTo: \"a\n" + strings.Repeat("\n", 1000) + "b\"\n":    "a" + strings.Repeat("\n", 1000) + "b",
		"applyTo: a\n" + strings.Repeat("\n", 1000) + "  b\n":      "a" + strings.Repeat("\n", 1000) + "b",
		"applyTo: |-\n" + strings.Repeat("  "+long+"\n", 3) + "\n": strings.TrimSuffix(strings.Repeat(long+"\n", 3), "\n"),
	} {
		entries, err := vscodefront.Read([]byte(header), keysRead, always)
		if err != nil || len(entries) != 1 || string(entries[0].Text.Text) != want {
			t.Errorf("%.20q: got %.80v, error %v", header, entries, err)
		}
	}
}

func TestReadRefusesListsNestedTooDeep(t *testing.T) {
	flow := func(depth int) string {
		return "x: " + strings.Repeat("[", depth) + strings.Repeat("]", depth) + "\napplyTo: a\n"
	}
	block := func(depth int) string { return strings.Repeat("- ", depth) + "a\n" }
	for _, row := range []struct {
		name, header string
		want         error
	}{
		{"brackets as deep as they may be", flow(999), nil},
		{"brackets deeper", flow(1000), vscodefront.ErrTooDeep},
		{"dashes as deep as they may be", "x:\n  " + block(999), nil},
		{"dashes deeper", "x:\n  " + block(1000), vscodefront.ErrTooDeep},
		{"braces deeper", "x: " + strings.Repeat("{a: ", 1000), vscodefront.ErrTooDeep},
		{"many beside each other", "x: [" + strings.Repeat("[], ", 3000) + "]\n", nil},
	} {
		if _, err := vscodefront.Read([]byte(row.header), keysRead, always); !errors.Is(err, row.want) {
			t.Errorf("%s: got %v, want %v", row.name, err, row.want)
		}
	}
}

func TestReadKeepsALimitedPartOfLongTextThatItPutsTogether(t *testing.T) {
	const kept = 1 << 17
	for name, header := range map[string]string{
		"quotes":                `applyTo: "` + strings.Repeat("a", kept+500) + `"`,
		"a block":               "applyTo: |\n  " + strings.Repeat("a", kept+500) + "\n",
		"a block's line ends":   "applyTo: |+\n  a\n" + strings.Repeat("\n", kept+500),
		"plain lines":           "applyTo: a\n  " + strings.Repeat("a", kept+500) + "\n",
		"plain blank lines":     "applyTo: a" + strings.Repeat("\n", kept+500) + "  b\n",
		"plain lines in a list": "applyTo: {x: a\n  " + strings.Repeat("a", kept+500) + "}\n",
	} {
		entry := readApplyTo(t, header)
		if len(entry.Text.Text) > kept {
			t.Errorf("%s: kept %d bytes", name, len(entry.Text.Text))
		}
	}
}
