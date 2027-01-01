// Package app holds the comparison of two timetable files.
package app

import (
	"fmt"

	"example.com/ferrytimes/internal/domain"
)

// Loader reads a timetable.
type Loader interface {
	Load(path string) (domain.Timetable, error)
}

// Recorder keeps the outcome of a comparison.
type Recorder interface {
	Save(changes []domain.Change) error
}

// Comparison compares timetables. History may be nil.
type Comparison struct {
	Tables  Loader
	History Recorder
}

// Run compares the timetable in the file before with the one in after.
func (c Comparison) Run(before, after string) ([]domain.Change, error) {
	was, err := c.Tables.Load(before)
	if err != nil {
		return nil, fmt.Errorf("old timetable: %w", err)
	}
	is, err := c.Tables.Load(after)
	if err != nil {
		return nil, fmt.Errorf("new timetable: %w", err)
	}
	changes := domain.Diff(was, is)
	if c.History != nil {
		if err := c.History.Save(changes); err != nil {
			return nil, fmt.Errorf("keep history: %w", err)
		}
	}
	return changes, nil
}
