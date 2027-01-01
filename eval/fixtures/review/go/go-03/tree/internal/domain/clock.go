package domain

import (
	"fmt"
	"strconv"
)

// DayMinutes is the number of minutes in a day.
const DayMinutes = 24 * 60

// Clock is a time of day in minutes after midnight.
type Clock int

// ParseClock reads a time of day written as HH:MM on a 24-hour clock.
func ParseClock(text string) (Clock, error) {
	if len(text) != len("15:04") || text[2] != ':' {
		return 0, fmt.Errorf("%q is not a time such as 06:30", text)
	}
	hours, err := strconv.ParseUint(text[:2], 10, 8)
	if err != nil || hours > 23 {
		return 0, fmt.Errorf("%q does not have an hour from 00 to 23", text)
	}
	minutes, err := strconv.ParseUint(text[3:], 10, 8)
	if err != nil || minutes > 59 {
		return 0, fmt.Errorf("%q does not have a minute from 00 to 59", text)
	}
	return Clock(hours*60 + minutes), nil
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", int(c)/60, int(c)%60)
}
