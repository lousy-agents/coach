package vscodefront_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"
)

// headerReading is what the code of VS Code 1.151.0 reads from a file's header for the keys applyTo, see and x.
type headerReading struct {
	Text    string         `json:"text"`
	Entries []entryReading `json:"entries"`
}

type entryReading struct {
	Key       string   `json:"key"`
	Text      string   `json:"text"`
	Items     []string `json:"items"`
	IsMapping bool     `json:"mapping"`
}

func readHeaderReadings(t *testing.T) []headerReading {
	t.Helper()
	body, err := os.ReadFile("testdata/headers-1.151.0.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []headerReading
	if err := json.Unmarshal(body, &rows); err != nil || len(rows) == 0 {
		t.Fatalf("got %d rows, error %v", len(rows), err)
	}
	return rows
}

// withoutItems returns entries with no items for applyTo, which Read is asked to leave out.
func withoutItems(entries []entryReading) []entryReading {
	kept := []entryReading{}
	for _, entry := range entries {
		if entry.Key == "applyTo" && entry.Items != nil {
			entry.Items = []string{}
		}
		kept = append(kept, entry)
	}
	return kept
}

func readingOf(entry vscodefront.Entry) entryReading {
	reading := entryReading{Key: string(entry.Key.Text), Text: string(entry.Text.Text), IsMapping: entry.Kind == vscodefront.Mapping}
	if entry.Kind == vscodefront.List {
		reading.Items = []string{}
		for _, item := range entry.Items {
			reading.Items = append(reading.Items, string(item.Text))
		}
	}
	return reading
}
