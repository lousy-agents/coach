// Package sheet writes results as text.
package sheet

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/racebook/internal/race"
)

// clock writes a time in hours, minutes and seconds. A begun second counts.
func clock(d time.Duration) string {
	s := int((d + time.Second - 1) / time.Second)
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
}

// pace writes the time for each km.
func pace(d time.Duration, km float64) string {
	s := int(d.Seconds()/km + 0.5)
	return fmt.Sprintf("%d:%02d/km", s/60, s%60)
}

// width returns the length of the longest text.
func width(n int, text func(i int) string) int {
	longest := 0
	for i := range n {
		longest = max(longest, utf8.RuneCountInString(text(i)))
	}
	return longest
}

// Results lists finishers with place, bib, name, category, club and time.
func Results(placed []race.Placed) string {
	name := width(len(placed), func(i int) string { return placed[i].Runner.Name })
	category := width(len(placed), func(i int) string { return placed[i].Runner.Category })
	club := width(len(placed), func(i int) string { return placed[i].Runner.Club })
	var b strings.Builder
	for _, p := range placed {
		fmt.Fprintf(&b, "%3d %5d  %-*s  %-*s  %-*s  %s\n", p.Place, p.Runner.Bib,
			name, p.Runner.Name, category, p.Runner.Category, club, p.Runner.Club, clock(p.Time()))
	}
	return b.String()
}

// Runner lists the times of one runner at the gates.
func Runner(course []race.Gate, result race.Result) string {
	gates := course[1:]
	name := width(len(gates), func(i int) string { return gates[i].Name })
	var b strings.Builder
	fmt.Fprintf(&b, "%d %s, %s\n", result.Runner.Bib, result.Runner.Name, result.Runner.Club)
	for i, gate := range gates {
		fmt.Fprintf(&b, "%-*s  %4.1f km", name, gate.Name, gate.Km)
		if split := result.Splits[i]; split > 0 {
			fmt.Fprintf(&b, "  %s  %s\n", clock(split), pace(split, gate.Km-course[0].Km))
			continue
		}
		b.WriteString("  no read\n")
	}
	return b.String()
}

// Missing lists the runners who have no time at some gates.
func Missing(course []race.Gate, results []race.Result) string {
	var b strings.Builder
	for _, result := range results {
		var gates []string
		for i, split := range result.Splits {
			if split == 0 {
				gates = append(gates, course[i+1].Name)
			}
		}
		if len(gates) > 0 {
			fmt.Fprintf(&b, "%d %s: no read at %s\n", result.Runner.Bib, result.Runner.Name, strings.Join(gates, ", "))
		}
	}
	return b.String()
}

// Winners lists the first places of each category.
func Winners(all []race.Winners) string {
	var b strings.Builder
	for _, w := range all {
		fmt.Fprintf(&b, "%s\n", w.Category)
		for _, p := range w.Placed {
			fmt.Fprintf(&b, "  %d. %s, %s, %s\n", p.Place, p.Runner.Name, p.Runner.Club, clock(p.Time()))
		}
	}
	return b.String()
}
