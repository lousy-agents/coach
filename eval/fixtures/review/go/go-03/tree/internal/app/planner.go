package app

import (
	"fmt"

	"example.com/greenhouse/internal/domain"
)

// SettingsSource gives the valid settings kept under a path.
type SettingsSource interface {
	Load(path string) (domain.Settings, error)
}

// DayPlan is what a grower needs to know about one day.
type DayPlan struct {
	Site      string
	Runs      []domain.Run
	Peak      domain.Peak
	PumpLimit int
}

// OverPump reports whether the valves ask for more than the pump can give.
func (p DayPlan) OverPump() bool {
	return p.PumpLimit > 0 && p.Peak.LitresPerMinute > p.PumpLimit
}

// Planner works out plans from a site's settings.
type Planner struct {
	settings SettingsSource
}

func NewPlanner(settings SettingsSource) *Planner {
	return &Planner{settings: settings}
}

// Plan works out the day for the whole site, or for one zone if zone is not
// empty.
func (p *Planner) Plan(path, zone string) (DayPlan, error) {
	settings, err := p.settings.Load(path)
	if err != nil {
		return DayPlan{}, fmt.Errorf("load settings: %w", err)
	}
	if zone != "" {
		settings, err = settings.Only(zone)
		if err != nil {
			return DayPlan{}, err
		}
	}
	runs := domain.PlanDay(settings)
	return DayPlan{
		Site:      settings.Site,
		Runs:      runs,
		Peak:      domain.PeakFlow(runs),
		PumpLimit: settings.PumpLimit,
	}, nil
}
