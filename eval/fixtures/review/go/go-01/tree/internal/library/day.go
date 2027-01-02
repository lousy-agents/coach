package library

import (
	"fmt"
	"time"
)

const dayLayout = "2006-01-02"

// Day is a calendar day in the form 2006-01-02, so that days sort as text.
type Day string

// ParseDay reads a day in the form 2006-01-02.
func ParseDay(s string) (Day, error) {
	if _, err := time.Parse(dayLayout, s); err != nil {
		return "", fmt.Errorf("%q is not a date like 2026-03-31", s)
	}
	return Day(s), nil
}

// DayOf returns the day of t in its own time zone.
func DayOf(t time.Time) Day {
	return Day(t.Format(dayLayout))
}

// AddDays returns the day n days after d.
func (d Day) AddDays(n int) Day {
	t, err := time.Parse(dayLayout, string(d))
	if err != nil {
		return d
	}
	return DayOf(t.AddDate(0, 0, n))
}
