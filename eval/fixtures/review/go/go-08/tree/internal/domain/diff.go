package domain

import (
	"fmt"
	"slices"
)

// Change is one difference between two timetables.
type Change struct {
	Key
	Text string `json:"text"`
}

// Diff returns what is different in after, ordered by route and sailing.
func Diff(before, after Timetable) []Change {
	var changes []Change
	for key, was := range before.sailings {
		is, ok := after.sailings[key]
		if !ok {
			changes = append(changes, Change{Key: key, Text: "withdrawn"})
			continue
		}
		if was != is {
			changes = append(changes, Change{Key: key, Text: describe(was, is)})
		}
	}
	for key, is := range after.sailings {
		if _, ok := before.sailings[key]; !ok {
			changes = append(changes, Change{Key: key, Text: fmt.Sprintf("new, departs %s", is.Departs)})
		}
	}
	slices.SortFunc(changes, func(a, b Change) int { return a.Key.Compare(b.Key) })
	return changes
}

func describe(was, is Sailing) string {
	switch {
	case is.Cancelled && !was.Cancelled:
		return "cancelled"
	case was.Cancelled && !is.Cancelled:
		return "runs again"
	default:
		return fmt.Sprintf("%s-%s is now %s-%s", was.Departs, was.Arrives, is.Departs, is.Arrives)
	}
}
