package practice

import (
	"fmt"
	"slices"
	"time"
)

// SlotLength is the length of every appointment.
const SlotLength = 30 * time.Minute

// Doctor is a doctor with regular hours.
type Doctor struct {
	Name          string
	weekdays      []time.Weekday
	opens, closes time.Time // only the time of day counts
}

// NewDoctor checks the hours of a doctor, such as Monday from 09:00 to 12:30.
func NewDoctor(name string, weekdays []string, opens, closes string) (Doctor, error) {
	d := Doctor{Name: name}
	for _, text := range weekdays {
		day := slices.IndexFunc([]int{0, 1, 2, 3, 4, 5, 6}, func(i int) bool { return time.Weekday(i).String() == text })
		if day < 0 {
			return Doctor{}, fmt.Errorf("doctor %s: %q is not a weekday", name, text)
		}
		d.weekdays = append(d.weekdays, time.Weekday(day))
	}
	var err error
	if d.opens, err = time.Parse("15:04", opens); err != nil {
		return Doctor{}, fmt.Errorf("doctor %s: %w", name, err)
	}
	if d.closes, err = time.Parse("15:04", closes); err != nil {
		return Doctor{}, fmt.Errorf("doctor %s: %w", name, err)
	}
	if name == "" || d.closes.Sub(d.opens) < SlotLength {
		return Doctor{}, fmt.Errorf("doctor %q needs a name and hours for at least one appointment", name)
	}
	return d, nil
}

// slots returns when the appointments of a day begin. Only the date and the
// zone of day count.
func (d Doctor) slots(day time.Time) []time.Time {
	if !slices.Contains(d.weekdays, day.Weekday()) {
		return nil
	}
	at := func(clock time.Time) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, day.Location())
	}
	var slots []time.Time
	for start := at(d.opens); !start.Add(SlotLength).After(at(d.closes)); start = start.Add(SlotLength) {
		slots = append(slots, start)
	}
	return slots
}
