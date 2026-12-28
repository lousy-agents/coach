package claudefront_test

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/noshow/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/noshow/internal/yamlblock"
)

// blockReading is how a file's text is read by a copy of Claude Code 2.1.358's way with rules, written from what it was
// observed to load and run on Bun 1.5.0, whose YAML parser it holds: where the rest of the file starts, 0 when there is no
// frontmatter, and an error or the patterns of paths.
type blockReading struct {
	Text     string   `json:"text"`
	Body     int      `json:"body"`
	Error    string   `json:"error"`
	Patterns []string `json:"patterns"`
}

func always() bool { return true }

var blockErrors = map[string]error{"": nil, "syntax": yamlblock.ErrSyntax, "not a mapping": yamlblock.ErrNotMapping}

func TestReadReadsWhatClaudeCodeReads(t *testing.T) {
	for i, row := range readBlockReadings(t) {
		block, found := claudefront.Find([]byte(row.Text))
		if found != (row.Body > 0) || block.Body != row.Body {
			t.Errorf("row %d, %q: got frontmatter %t up to %d, want %d", i, row.Text, found, block.Body, row.Body)
		}
		if !found {
			continue
		}
		text := row.Text[block.Start:block.End]
		keys, err := claudefront.Read([]byte(text), always)
		if !errors.Is(err, blockErrors[row.Error]) {
			t.Errorf("row %d, %q: got error %v, want %q", i, row.Text, err, row.Error)
		}
		if err != nil {
			continue
		}
		var patterns []string
		keys.Patterns(always, func(pattern claudefront.Pattern) { patterns = append(patterns, pattern.Text) })
		if !slices.Equal(patterns, row.Patterns) {
			t.Errorf("row %d, %q: got %q, want %q", i, row.Text, patterns, row.Patterns)
		}
		checkPlaces(t, i, text, keys)
	}
}

// checkPlaces checks that each text of paths stands in block where Strings says, but for one that is written in another way:
// in quotes, as a block or as an alias.
func checkPlaces(t *testing.T, row int, block string, keys claudefront.Keys) {
	t.Helper()
	keys.Strings("paths", func(text string, at yamlblock.Span) bool {
		written := block[at.Start:at.End]
		isAsWritten := !strings.ContainsAny(written, "\r\n") && (written == "" || !strings.ContainsAny(written[:1], `"'|>*`))
		if isAsWritten && written != text {
			t.Errorf("row %d, %q: %q is placed at %q", row, block, text, written)
		}
		return true
	})
}

func readBlockReadings(t *testing.T) []blockReading {
	t.Helper()
	body, err := os.ReadFile("testdata/blocks-2.1.358.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []blockReading
	if err := json.Unmarshal(body, &rows); err != nil || len(rows) == 0 {
		t.Fatalf("got %d rows, error %v", len(rows), err)
	}
	return rows
}
