// Package domain holds timetables and the rules for comparing them.
package domain

import (
	"errors"
	"fmt"
	"strings"
)

var ErrDuplicate = errors.New("sailing is in the timetable twice")

const minutesPerDay = 24 * 60

// Clock is a time of day in minutes after midnight.
type Clock int

// ParseClock reads a time such as 07:30. Both parts have two digits.
func ParseClock(text string) (Clock, error) {
	if len(text) != 5 || text[2] != ':' {
		return 0, fmt.Errorf("time %q is not HH:MM", text)
	}
	digits := [4]int{}
	for i, at := range []int{0, 1, 3, 4} {
		if text[at] < '0' || text[at] > '9' {
			return 0, fmt.Errorf("time %q is not HH:MM", text)
		}
		digits[i] = int(text[at] - '0')
	}
	hours, minutes := digits[0]*10+digits[1], digits[2]*10+digits[3]
	if hours > 23 || minutes > 59 {
		return 0, fmt.Errorf("there is no time %q", text)
	}
	return Clock(hours*60 + minutes), nil
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", int(c)/60, int(c)%60)
}

// Until returns the minutes from c to later, across midnight if need be.
func (c Clock) Until(later Clock) int {
	return (int(later) - int(c) + minutesPerDay) % minutesPerDay
}

// Key names a sailing within a timetable.
type Key struct {
	Route  string `json:"route"`
	Number string `json:"sailing"`
}

func (k Key) String() string {
	return k.Route + " " + k.Number
}

func (k Key) Compare(other Key) int {
	if byRoute := strings.Compare(k.Route, other.Route); byRoute != 0 {
		return byRoute
	}
	return strings.Compare(k.Number, other.Number)
}

// Sailing is one crossing. It takes place every day unless it is cancelled.
type Sailing struct {
	Key
	Departs   Clock
	Arrives   Clock
	Cancelled bool
}

// Timetable holds sailings, each under its own key.
type Timetable struct {
	sailings map[Key]Sailing
}

func NewTimetable(sailings []Sailing) (Timetable, error) {
	table := Timetable{sailings: make(map[Key]Sailing, len(sailings))}
	for _, sailing := range sailings {
		if sailing.Route == "" || sailing.Number == "" {
			return Timetable{}, fmt.Errorf("the sailing at %s has no route or no number", sailing.Departs)
		}
		if _, dup := table.sailings[sailing.Key]; dup {
			return Timetable{}, fmt.Errorf("%w: %s", ErrDuplicate, sailing.Key)
		}
		table.sailings[sailing.Key] = sailing
	}
	return table, nil
}

func (t Timetable) Len() int {
	return len(t.sailings)
}
