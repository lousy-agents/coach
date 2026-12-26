package vscodefront_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"
)

func always() bool { return true }

var keysRead = vscodefront.Keys{WithItems: []string{"see", "x"}, WithoutItems: []string{"applyTo"}}

func TestReadReadsWhatVSCodeReads(t *testing.T) {
	for i, row := range readHeaderReadings(t) {
		header, found := vscodefront.Find([]byte(row.Text), always)
		if !found {
			t.Errorf("row %d, %q: got no header", i, row.Text)
			continue
		}
		block := row.Text[header.Start:header.End]
		entries, err := vscodefront.Read([]byte(block), keysRead, always)
		if err != nil {
			t.Errorf("row %d, %q: got error %v", i, row.Text, err)
			continue
		}
		got := []entryReading{}
		for _, entry := range entries {
			got = append(got, readingOf(entry))
			checkPlaces(t, i, block, append(entry.Items, entry.Key, entry.Text))
		}
		if want := withoutItems(row.Entries); !reflect.DeepEqual(got, want) {
			t.Errorf("row %d, %q: got %+v, want %+v", i, row.Text, got, want)
		}
	}
}

// checkPlaces checks that each scalar of one line stands in block where Read says, with its quotes when it has any.
func checkPlaces(t *testing.T, row int, block string, scalars []vscodefront.Scalar) {
	t.Helper()
	for _, scalar := range scalars {
		written := block[scalar.Start:scalar.End]
		if strings.ContainsAny(written, "\r\n") || len(scalar.Text) == 0 {
			continue
		}
		if scalar.IsPlain && written != string(scalar.Text) || !scalar.IsPlain && !strings.ContainsAny(written[:1], `"'|>`) {
			t.Errorf("row %d, %q: %q is placed at %q", row, block, scalar.Text, written)
		}
	}
}
