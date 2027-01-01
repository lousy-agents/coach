// Package tide computes the height of the water from high and low waters.
package tide

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"
)

// ErrNotCovered is returned for a moment outside of a series.
var ErrNotCovered = errors.New("the table does not cover")

// Kind says whether an extreme is a high or a low water.
type Kind int

// The two kinds of extremes.
const (
	Low Kind = iota
	High
)

func (k Kind) String() string {
	if k == High {
		return "high"
	}
	return "low"
}

// Extreme is a high or a low water.
type Extreme struct {
	Time   time.Time
	Kind   Kind
	Height float64 // metres above chart datum
}

// Series is the high and low waters of one place in turn.
type Series struct {
	extremes []Extreme
}

// NewSeries checks that the extremes are in order, that high and low waters
// alternate and that the water rises to each high and falls to each low water.
func NewSeries(extremes []Extreme) (Series, error) {
	if len(extremes) < 2 {
		return Series{}, errors.New("a table needs at least two entries")
	}
	for i, b := range extremes[1:] {
		a := extremes[i]
		at := b.Time.Format("2006-01-02 15:04")
		if !b.Time.After(a.Time) {
			return Series{}, fmt.Errorf("the entry of %s is not later than the one before", at)
		}
		if a.Kind == b.Kind {
			return Series{}, fmt.Errorf("the entry of %s is a second %s water in a row", at, b.Kind)
		}
		if b.Height == a.Height || (b.Height > a.Height) != (b.Kind == High) {
			return Series{}, fmt.Errorf("the %s water of %s does not fit the height before", b.Kind, at)
		}
	}
	return Series{extremes: slices.Clone(extremes)}, nil
}

// Span returns the times of the first and the last entry.
func (s Series) Span() (first, last time.Time) {
	if len(s.extremes) == 0 {
		return time.Time{}, time.Time{}
	}
	return s.extremes[0].Time, s.extremes[len(s.extremes)-1].Time
}

// Between returns the extremes from one moment up to, but not including, another.
func (s Series) Between(from, to time.Time) []Extreme {
	var found []Extreme
	for _, e := range s.extremes {
		if !e.Time.Before(from) && e.Time.Before(to) {
			found = append(found, e)
		}
	}
	return found
}

// HeightAt returns the height at a moment and whether the water is rising.
func (s Series) HeightAt(t time.Time) (height float64, rising bool, err error) {
	i := slices.IndexFunc(s.extremes, func(e Extreme) bool { return !e.Time.Before(t) })
	if i < 0 || i == 0 && !s.extremes[0].Time.Equal(t) {
		return 0, false, fmt.Errorf("%w %s", ErrNotCovered, t.Format("2006-01-02 15:04"))
	}
	i = max(i, 1)
	a, b := s.extremes[i-1], s.extremes[i]
	part := float64(t.Sub(a.Time)) / float64(b.Time.Sub(a.Time))
	height = a.Height + (b.Height-a.Height)*(1-math.Cos(math.Pi*part))/2
	return height, b.Kind == High, nil
}

// Extremes returns the highest high water and the lowest low water from one
// moment up to, but not including, another.
func (s Series) Extremes(from, to time.Time) (highest, lowest Extreme, err error) {
	found := s.Between(from, to)
	if len(found) < 2 {
		return Extreme{}, Extreme{}, fmt.Errorf("%w these days", ErrNotCovered)
	}
	byHeight := func(a, b Extreme) int {
		switch {
		case a.Height < b.Height:
			return -1
		case a.Height > b.Height:
			return 1
		}
		return 0
	}
	return slices.MaxFunc(found, byHeight), slices.MinFunc(found, byHeight), nil
}
