package app

import "fmt"

// Checker tells whether a settings file can be used.
type Checker struct {
	settings SettingsSource
}

func NewChecker(settings SettingsSource) *Checker {
	return &Checker{settings: settings}
}

// Check returns the number of zones in a settings file that is in order.
func (c *Checker) Check(path string) (int, error) {
	settings, err := c.settings.Load(path)
	if err != nil {
		return 0, fmt.Errorf("check %s: %w", path, err)
	}
	return len(settings.Zones), nil
}
