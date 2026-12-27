package vscodefront_test

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"
)

// Each header is one long token, or many short ones, of about 64 KiB.
func TestReadCallsTickForEachFewHundredBytes(t *testing.T) {
	const size = 1 << 16
	for name, header := range map[string]string{
		"plain text":            "applyTo: " + strings.Repeat("a", size),
		"quotes":                `applyTo: "` + strings.Repeat("a", size) + `"`,
		"escapes":               `applyTo: "` + strings.Repeat(`\n`, size/2) + `"`,
		"hex escapes":           `applyTo: "` + strings.Repeat(`\x41`, size/4) + `"`,
		"long code points":      `applyTo: "` + strings.Repeat(`\U00000041`, size/10) + `"`,
		"doubled quotes":        `applyTo: '` + strings.Repeat("''", size/2) + `'`,
		"blank lines in quotes": `applyTo: "` + strings.Repeat("\n", size) + `"`,
		"CRLF lines in quotes":  `applyTo: "` + strings.Repeat("\r\n", size/2) + `"`,
		"spaces":                "applyTo:" + strings.Repeat(" ", size) + "a",
		"spaces in quotes":      `applyTo: "a` + strings.Repeat("\n"+strings.Repeat(" ", 254), size/255) + `"`,
		"a block of lines":      "applyTo: |\n" + strings.Repeat("  a\n", size/4),
		"a block of long lines": "applyTo: |\n" + strings.Repeat("  "+strings.Repeat("a", 254)+"\n", size/257),
		"short lines":           "applyTo: a\n" + strings.Repeat("b: c\n", size/5),
		"blank lines":           "applyTo: a\n" + strings.Repeat("\n", size),
		"many items":            "applyTo: [" + strings.Repeat("a,", size/2) + "]\n",
		"directives":            strings.Repeat("%\n", size/2) + "applyTo: a\n",
	} {
		checkTicks(t, name, []byte(header), size/300)
	}
}

func checkTicks(t *testing.T, name string, header []byte, least int) {
	t.Helper()
	total := 0
	if _, err := vscodefront.Read(header, keysRead, func() bool { total++; return true }); err != nil || total < least {
		t.Errorf("%s: got %d ticks, error %v", name, total, err)
	}
	for _, stopAt := range []int{1, 2, total / 2, total} {
		count := 0
		_, _ = vscodefront.Read(header, keysRead, func() bool { count++; return count < stopAt })
		if count > stopAt+3 {
			t.Errorf("%s: %d more ticks after one said stop", name, count-stopAt)
		}
	}
}

func TestFindCallsTickForEachFewHundredBytesOfALine(t *testing.T) {
	const size = 1 << 16
	text := []byte("---\n" + strings.Repeat("a", size) + "\n---\n")
	total := 0
	vscodefront.Find(text, func() bool { total++; return true })
	if total < size/300 {
		t.Errorf("got %d ticks for a line of %d bytes", total, size)
	}
}

func TestFindCallsTickForEachLine(t *testing.T) {
	text := []byte("---\n" + strings.Repeat("a\n", 1000) + "---\n")
	total := 0
	vscodefront.Find(text, func() bool { total++; return true })
	if total < 1000 {
		t.Errorf("got %d ticks for 1,000 lines", total)
	}

	total = 0
	vscodefront.Find(text, func() bool { total++; return total < 10 })
	if total != 10 {
		t.Errorf("got %d ticks after the tenth said stop", total)
	}
}
