package yamlblock_test

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// bunReading is what Bun.YAML.parse of Bun 1.5.0, the parser inside Claude Code 2.1.358, gives for a text: an error, or
// what the key paths holds, which is nothing when the text does not have it.
type bunReading struct {
	Text    string   `json:"text"`
	Error   string   `json:"error"`
	IsNull  bool     `json:"null"`
	Strings []string `json:"strings"`
}

func always() bool { return true }

func TestParseReadsWhatBunReads(t *testing.T) {
	for i, row := range readBunReadings(t) {
		mapping, err := yamlblock.Parse([]byte(row.Text), always)
		if want := bunErrors[row.Error]; !errors.Is(err, want) {
			t.Errorf("row %d, %q: got error %v, want %v", i, row.Text, err, want)
		}
		if err != nil {
			continue
		}
		value, found := mapping.Value("paths")
		if want := row.IsNull || row.Strings != nil; found != want {
			t.Errorf("row %d, %q: got a value %t, want %t", i, row.Text, found, want)
		}
		if !found {
			continue
		}
		if value.IsNull() != row.IsNull {
			t.Errorf("row %d, %q: got null %t, want %t", i, row.Text, value.IsNull(), row.IsNull)
		}
		if got := stringsOf(value, row.Text, i, t); !slices.Equal(got, row.Strings) {
			t.Errorf("row %d, %q: got %q, want %q", i, row.Text, got, row.Strings)
		}
	}
}

var bunErrors = map[string]error{"": nil, "syntax": yamlblock.ErrSyntax, "not a mapping": yamlblock.ErrNotMapping}

// stringsOf returns the strings of value, and checks that the place it gives for each, read on its own, says the same.
func stringsOf(value yamlblock.Value, text string, row int, t *testing.T) []string {
	t.Helper()
	var found []string
	value.Strings(func(got string, at yamlblock.Span) bool {
		found = append(found, got)
		written := text[at.Start:at.End]
		if strings.ContainsAny(written, "\r\n") {
			return true
		}
		alone, err := yamlblock.Parse([]byte("x: "+written+"\n"), always)
		again, _ := alone.Value("x")
		if said, isText := again.Text(); err == nil && (!isText || said != got) {
			t.Errorf("row %d, %q: %q is placed at %q", row, text, got, written)
		}
		return true
	})
	return found
}

func readBunReadings(t *testing.T) []bunReading {
	t.Helper()
	body, err := os.ReadFile("testdata/bun-1.5.0.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []bunReading
	if err := json.Unmarshal(body, &rows); err != nil || len(rows) == 0 {
		t.Fatalf("got %d rows, error %v", len(rows), err)
	}
	return rows
}
