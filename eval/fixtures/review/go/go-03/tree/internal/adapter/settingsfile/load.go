// Package settingsfile reads greenhouse settings from JSON files.
package settingsfile

import (
	"encoding/json"
	"fmt"
	"os"

	"example.com/greenhouse/internal/domain"
)

type fileSettings struct {
	Site      string     `json:"site"`
	PumpLimit int        `json:"pump_litres_per_minute"`
	Zones     []fileZone `json:"zones"`
}

type fileZone struct {
	Name            string `json:"name"`
	LitresPerMinute int    `json:"litres_per_minute"`
	Minutes         int    `json:"minutes"`
	First           string `json:"first"`
	EveryHours      int    `json:"every_hours"`
}

// Files loads settings from the file system.
type Files struct{}

// Load reads and validates the settings file at path.
func (Files) Load(path string) (domain.Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Settings{}, err
	}
	var file fileSettings
	if err := json.Unmarshal(data, &file); err != nil {
		return domain.Settings{}, fmt.Errorf("read JSON: %w", err)
	}
	settings := domain.Settings{Site: file.Site, PumpLimit: file.PumpLimit}
	for i, entry := range file.Zones {
		first, err := domain.ParseClock(entry.First)
		if err != nil {
			return domain.Settings{}, &domain.KeyError{Key: fmt.Sprintf("zones[%d].first", i), Reason: err.Error()}
		}
		settings.Zones = append(settings.Zones, domain.Zone{
			Name:            entry.Name,
			LitresPerMinute: entry.LitresPerMinute,
			Minutes:         entry.Minutes,
			First:           first,
			EveryHours:      entry.EveryHours,
		})
	}
	if err := settings.Validate(); err != nil {
		return domain.Settings{}, err
	}
	return settings, nil
}
