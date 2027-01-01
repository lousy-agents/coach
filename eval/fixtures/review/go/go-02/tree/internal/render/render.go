// Package render writes answers about the tide as text.
package render

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/tidebook/internal/almanac"
	"example.com/tidebook/internal/tide"
)

const longDay = "Monday 2 January 2006"

// Harbours lists harbours with the days that their tables cover.
func Harbours(harbours []almanac.Harbour) string {
	keys, names := 0, 0
	for _, h := range harbours {
		keys = max(keys, utf8.RuneCountInString(h.Key))
		names = max(names, utf8.RuneCountInString(h.Name))
	}
	var b strings.Builder
	for _, h := range harbours {
		first, last := h.Tide.Span()
		fmt.Fprintf(&b, "%-*s  %-*s  %s to %s\n", keys, h.Key, names, h.Name,
			first.Format(time.DateOnly), last.Format(time.DateOnly))
	}
	return b.String()
}

// Day lists the extremes of one day.
func Day(name string, day time.Time, extremes []tide.Extreme) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s, %s\n", name, day.Format(longDay))
	if len(extremes) == 0 {
		b.WriteString("no high or low water\n")
	}
	for _, e := range extremes {
		fmt.Fprintf(&b, "%s  %-4s  %5.2f m\n", e.Time.Format("15:04"), e.Kind, e.Height)
	}
	return b.String()
}

// Height is the answer to how high the water is at a moment.
func Height(name string, at time.Time, height float64, rising bool) string {
	direction := "falling"
	if rising {
		direction = "rising"
	}
	return fmt.Sprintf("%s, %s: %.2f m, %s\n", name, at.Format(longDay+", 15:04"), height, direction)
}

// Extremes is the highest and the lowest water of some days.
func Extremes(highest, lowest tide.Extreme) string {
	var b strings.Builder
	for _, e := range []struct {
		word string
		tide.Extreme
	}{{"highest", highest}, {"lowest", lowest}} {
		fmt.Fprintf(&b, "%-7s  %5.2f m  %s\n", e.word, e.Height, e.Time.Format(longDay+", 15:04"))
	}
	return b.String()
}
