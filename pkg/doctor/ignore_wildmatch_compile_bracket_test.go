package doctor

import (
	"strings"
	"testing"
)

// TestCompileBracketReportsProgressAsItReads pins that a bracket reports how far it has read after each element, so the
// pattern compiler counts a long bracket's work as it goes rather than once it closes (review round 5, R5-M2). The run
// looks at its context every 1,024 steps of counted work, so this is what lets a deadline land inside a long bracket.
func TestCompileBracketReportsProgressAsItReads(t *testing.T) {
	tests := []struct {
		name, text string
	}{
		{"many [: that name no class", "[" + strings.Repeat("[:", 50_000) + "x]"},
		{"a long run of bytes", "[" + strings.Repeat("a", 100_000) + "]"},
		{"ranges and escapes", "[" + strings.Repeat(`a-z\]`, 20_000) + "]"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { checkBracketProgress(t, test.text) })
	}
}

// checkBracketProgress compiles the bracket text and fails unless it reported its progress at least every 4 bytes, up
// to its end.
func checkBracketProgress(t *testing.T, text string) {
	t.Helper()
	var reports []int
	progress := func(p int) bool {
		reports = append(reports, p)
		return true
	}

	_, end, ok := compileBracket(text, 1, &readCounter{}, progress)

	switch {
	case !ok || end != len(text):
		t.Fatalf("compileBracket = (end %d, ok %v), want (end %d, ok true)", end, ok, len(text))
	case len(reports) == 0:
		t.Fatal("compileBracket never reported its progress")
	case longestStep(reports, 1) > 4:
		t.Fatalf("the longest stretch between two progress reports is %d bytes, want at most 4", longestStep(reports, 1))
	case len(text)-reports[len(reports)-1] > 4:
		t.Fatalf("the last progress report is at %d of %d bytes", reports[len(reports)-1], len(text))
	}
}

// TestCompileBracketStopsWhenProgressSaysTheRunEnded pins that a bracket stops reading as soon as progress reports
// that the run has ended.
func TestCompileBracketStopsWhenProgressSaysTheRunEnded(t *testing.T) {
	text := "[" + strings.Repeat("a", 100_000) + "]"
	calls := 0
	progress := func(int) bool {
		calls++
		return calls < 10
	}

	_, _, ok := compileBracket(text, 1, &readCounter{}, progress)

	if ok || calls != 10 {
		t.Fatalf("compileBracket = (ok %v) after %d progress calls, want (ok false) after 10", ok, calls)
	}
}

// longestStep is the longest stretch between two successive positions, from start.
func longestStep(positions []int, start int) int {
	longest, previous := 0, start
	for _, p := range positions {
		longest = max(longest, p-previous)
		previous = p
	}
	return longest
}
