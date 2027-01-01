package domain

import (
	"cmp"
	"slices"
)

// Run is one opening of a zone's valve.
type Run struct {
	Zone            string
	Start           Clock
	Minutes         int
	LitresPerMinute int
}

// Litres is the water that the run uses.
func (r Run) Litres() int { return r.Minutes * r.LitresPerMinute }

// Peak is the moment of the day with the highest flow.
type Peak struct {
	At              Clock
	LitresPerMinute int
}

// PlanDay lists the runs that start on one day, in the order they start.
func PlanDay(s Settings) []Run {
	var runs []Run
	for _, zone := range s.Zones {
		for start := zone.First; start < DayMinutes; start += Clock(zone.EveryHours * 60) {
			runs = append(runs, Run{
				Zone:            zone.Name,
				Start:           start,
				Minutes:         zone.Minutes,
				LitresPerMinute: zone.LitresPerMinute,
			})
		}
	}
	slices.SortFunc(runs, func(a, b Run) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.Zone, b.Zone))
	})
	return runs
}

// TotalLitres adds up the water of all runs.
func TotalLitres(runs []Run) int {
	total := 0
	for _, run := range runs {
		total += run.Litres()
	}
	return total
}

// PeakFlow finds the first moment at which the open valves together draw the
// most. The flow can only rise when a run starts, so only starts are looked at.
func PeakFlow(runs []Run) Peak {
	var peak Peak
	for _, candidate := range runs {
		flow := 0
		for _, run := range runs {
			if run.Start <= candidate.Start && candidate.Start < run.Start+Clock(run.Minutes) {
				flow += run.LitresPerMinute
			}
		}
		if flow > peak.LitresPerMinute {
			peak = Peak{At: candidate.Start, LitresPerMinute: flow}
		}
	}
	return peak
}
