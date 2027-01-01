package domain

import (
	"fmt"
	"strings"
	"unicode"
)

const maxRunMinutes = 240

// Settings describe one site and the zones its pump feeds.
type Settings struct {
	Site string
	// PumpLimit is the flow the pump can hold in litres per minute. Zero means
	// that the site did not name one.
	PumpLimit int
	Zones     []Zone
}

// Zone is a bed or bench with its own valve.
type Zone struct {
	Name            string
	LitresPerMinute int
	Minutes         int
	First           Clock
	EveryHours      int
}

// KeyError says what is wrong with the value of one key in the settings.
type KeyError struct {
	Key    string
	Reason string
}

func (e *KeyError) Error() string { return e.Key + ": " + e.Reason }

// Validate returns the first rule that the settings break.
func (s Settings) Validate() error {
	if !printable(s.Site) {
		return &KeyError{Key: "site", Reason: "must be a name in printable characters"}
	}
	if s.PumpLimit < 0 {
		return &KeyError{Key: "pump_litres_per_minute", Reason: "must not be negative"}
	}
	if len(s.Zones) == 0 {
		return &KeyError{Key: "zones", Reason: "must list at least one zone"}
	}
	firstUse := make(map[string]int, len(s.Zones))
	for i, zone := range s.Zones {
		at := fmt.Sprintf("zones[%d]", i)
		if err := zone.validate(at); err != nil {
			return err
		}
		if earlier, used := firstUse[zone.Name]; used {
			return &KeyError{Key: at + ".name", Reason: fmt.Sprintf("%q is already the name of zones[%d]", zone.Name, earlier)}
		}
		firstUse[zone.Name] = i
	}
	return nil
}

func (z Zone) validate(at string) error {
	switch {
	case !printable(z.Name):
		return &KeyError{Key: at + ".name", Reason: "must be a name in printable characters"}
	case z.LitresPerMinute < 1:
		return &KeyError{Key: at + ".litres_per_minute", Reason: "must be at least 1"}
	case z.Minutes < 1 || z.Minutes > maxRunMinutes:
		return &KeyError{Key: at + ".minutes", Reason: fmt.Sprintf("must be from 1 to %d", maxRunMinutes)}
	case z.EveryHours < 1 || z.EveryHours > 24:
		return &KeyError{Key: at + ".every_hours", Reason: "must be from 1 to 24"}
	case z.Minutes >= z.EveryHours*60:
		return &KeyError{Key: at + ".minutes", Reason: "must be shorter than the time between two runs"}
	}
	return nil
}

// Only narrows the settings to one zone and keeps what the site says.
func (s Settings) Only(name string) (Settings, error) {
	for _, zone := range s.Zones {
		if zone.Name == name {
			s.Zones = []Zone{zone}
			return s, nil
		}
	}
	return Settings{}, fmt.Errorf("no zone is named %q", name)
}

func printable(name string) bool {
	if strings.TrimSpace(name) == "" {
		return false
	}
	return !strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) })
}
