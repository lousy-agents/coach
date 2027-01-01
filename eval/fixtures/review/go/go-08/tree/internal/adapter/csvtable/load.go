// Package csvtable reads timetables from CSV files.
package csvtable

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"example.com/ferrytimes/internal/domain"
)

var header = []string{"route", "sailing", "departs", "arrives", "status"}

// Files loads timetables by path.
type Files struct{}

// Load reads the timetable in the file at path.
func (Files) Load(path string) (domain.Timetable, error) {
	file, err := os.Open(path)
	if err != nil {
		return domain.Timetable{}, err
	}
	table, err := decode(file)
	if err := errors.Join(err, file.Close()); err != nil {
		return domain.Timetable{}, fmt.Errorf("%s: %w", path, err)
	}
	return table, nil
}

func decode(r io.Reader) (domain.Timetable, error) {
	rows := csv.NewReader(r)
	rows.FieldsPerRecord = len(header)
	first, err := rows.Read()
	if errors.Is(err, io.EOF) {
		return domain.Timetable{}, errors.New("the file is empty")
	}
	if err != nil {
		return domain.Timetable{}, err
	}
	if !slices.Equal(first, header) {
		return domain.Timetable{}, fmt.Errorf("the header is %q, want %q", strings.Join(first, ","), strings.Join(header, ","))
	}
	var sailings []domain.Sailing
	for {
		row, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return domain.NewTimetable(sailings)
		}
		if err != nil {
			return domain.Timetable{}, err
		}
		sailing, err := parseSailing(row)
		if err != nil {
			line, _ := rows.FieldPos(0)
			return domain.Timetable{}, fmt.Errorf("line %d: %w", line, err)
		}
		sailings = append(sailings, sailing)
	}
}

func parseSailing(row []string) (domain.Sailing, error) {
	departs, err := domain.ParseClock(strings.TrimSpace(row[2]))
	if err != nil {
		return domain.Sailing{}, fmt.Errorf("departs: %w", err)
	}
	arrives, err := domain.ParseClock(strings.TrimSpace(row[3]))
	if err != nil {
		return domain.Sailing{}, fmt.Errorf("arrives: %w", err)
	}
	sailing := domain.Sailing{
		Key:     domain.Key{Route: strings.TrimSpace(row[0]), Number: strings.TrimSpace(row[1])},
		Departs: departs,
		Arrives: arrives,
	}
	switch status := strings.TrimSpace(row[4]); status {
	case "running":
	case "cancelled":
		sailing.Cancelled = true
	default:
		return domain.Sailing{}, fmt.Errorf("unknown status %q", status)
	}
	return sailing, nil
}
