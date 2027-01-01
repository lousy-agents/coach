// Package race turns the times at the gates into results.
package race

import (
	"cmp"
	"slices"
	"time"
)

// Runner is somebody who entered the race.
type Runner struct {
	Bib      int
	Name     string
	Club     string
	Category string // W or M, mostly with an age, such as W45
}

// Gate is a place on the course where chips are read.
type Gate struct {
	Name string
	Km   float64
	File string
}

// Result is how a runner did.
type Result struct {
	Runner Runner
	// Splits are the times since the start at the gates after it, or 0 where
	// the chip was not read.
	Splits []time.Duration
}

// Time returns the time at the finish, or 0 for those who did not get there.
func (r Result) Time() time.Duration {
	if len(r.Splits) == 0 {
		return 0
	}
	return r.Splits[len(r.Splits)-1]
}

// Race is a race with the results of all runners in the order of their bibs.
type Race struct {
	Course  []Gate
	Results []Result
}

// New works out the results. For each gate, reads has the time of day by bib.
func New(course []Gate, runners []Runner, reads []map[int]time.Duration) *Race {
	r := &Race{Course: course}
	for _, runner := range runners {
		result := Result{Runner: runner, Splits: make([]time.Duration, len(course)-1)}
		start, started := reads[0][runner.Bib]
		for i := range result.Splits {
			at, ok := reads[i+1][runner.Bib]
			if started && ok && at > start {
				result.Splits[i] = at - start
			}
		}
		r.Results = append(r.Results, result)
	}
	slices.SortFunc(r.Results, func(a, b Result) int { return cmp.Compare(a.Runner.Bib, b.Runner.Bib) })
	return r
}

// Placed is a result with its place.
type Placed struct {
	Result
	Place int
}

// Finishers returns the results of those who finished and for whom include is
// true, the fastest first. Equal times share a place, and the next place is
// left out.
func (r *Race) Finishers(include func(Runner) bool) []Placed {
	var placed []Placed
	for _, result := range r.Results {
		if result.Time() > 0 && include(result.Runner) {
			placed = append(placed, Placed{Result: result})
		}
	}
	slices.SortStableFunc(placed, func(a, b Placed) int { return cmp.Compare(a.Time(), b.Time()) })
	for i := range placed {
		placed[i].Place = i + 1
		if i > 0 && placed[i].Time() == placed[i-1].Time() {
			placed[i].Place = placed[i-1].Place
		}
	}
	return placed
}
