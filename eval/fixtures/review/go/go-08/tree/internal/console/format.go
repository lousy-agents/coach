package console

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"example.com/airlog/internal/music"
	"example.com/airlog/internal/rota"
)

func formatLength(d time.Duration) string {
	s := int(d / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func formatSongs(songs []music.Song) string {
	var b strings.Builder
	for _, s := range songs {
		fmt.Fprintf(&b, "%-8s %5s  %s, %s\n", s.ID, formatLength(s.Length), s.Title, s.Artist)
	}
	return b.String()
}

func formatPlan(plan []rota.Entry) string {
	var b strings.Builder
	for _, e := range plan {
		fmt.Fprintf(&b, "%s %5s  %-8s %s\n", e.Start.Format(time.TimeOnly), formatLength(e.Length), e.ID, e.Title)
	}
	return b.String()
}

// formatCounts lists the songs that were played, the most popular first.
func formatCounts(songs []music.Song, plays []rota.Play) string {
	counts := map[string]int{}
	for _, p := range plays {
		counts[p.ID]++
	}
	played := slices.DeleteFunc(slices.Clone(songs), func(s music.Song) bool { return counts[s.ID] == 0 })
	slices.SortStableFunc(played, func(a, b music.Song) int { return cmp.Compare(counts[b.ID], counts[a.ID]) })
	var b strings.Builder
	for _, s := range played {
		fmt.Fprintf(&b, "%4d  %-8s %s, %s\n", counts[s.ID], s.ID, s.Title, s.Artist)
	}
	return b.String()
}
