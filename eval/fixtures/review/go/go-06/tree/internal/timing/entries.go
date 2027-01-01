package timing

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"example.com/racebook/internal/race"
)

// parseRunners reads the columns bib, name, club and category after a header.
func parseRunners(r io.Reader) ([]race.Runner, error) {
	in := csv.NewReader(r)
	in.FieldsPerRecord = 4
	if _, err := in.Read(); err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	var runners []race.Runner
	seen := map[int]bool{}
	for {
		row, err := in.Read()
		if errors.Is(err, io.EOF) {
			return runners, nil
		}
		if err != nil {
			return nil, err
		}
		line, _ := in.FieldPos(0)
		runner, err := parseRunner(row)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if seen[runner.Bib] {
			return nil, fmt.Errorf("line %d: bib %d is there twice", line, runner.Bib)
		}
		seen[runner.Bib] = true
		runners = append(runners, runner)
	}
}

func parseRunner(row []string) (race.Runner, error) {
	for i := range row {
		row[i] = strings.Join(strings.Fields(row[i]), " ")
	}
	bib, err := strconv.Atoi(row[0])
	if err != nil || bib < 1 {
		return race.Runner{}, fmt.Errorf("%q is not a bib", row[0])
	}
	if row[1] == "" {
		return race.Runner{}, fmt.Errorf("bib %d has no name", bib)
	}
	category := strings.ToUpper(row[3])
	if !strings.HasPrefix(category, "W") && !strings.HasPrefix(category, "M") {
		return race.Runner{}, fmt.Errorf("category %q begins with neither W nor M", row[3])
	}
	return race.Runner{Bib: bib, Name: row[1], Club: row[2], Category: category}, nil
}

// parseCourse reads lines like "21.0975 half.txt Halfway".
func parseCourse(r io.Reader) ([]race.Gate, error) {
	var course []race.Gate
	err := eachLine(r, func(fields []string) error {
		if len(fields) < 3 {
			return errors.New("want a distance, a file and a name")
		}
		km, err := strconv.ParseFloat(fields[0], 64)
		if err != nil || !(km >= 0 && km < 1000) {
			return fmt.Errorf("%q is not a distance in km", fields[0])
		}
		if n := len(course); n > 0 && km <= course[n-1].Km {
			return errors.New("the distance is not longer than the one before")
		}
		course = append(course, race.Gate{Km: km, File: fields[1], Name: strings.Join(fields[2:], " ")})
		return nil
	})
	if err == nil && len(course) < 2 {
		err = errors.New("a course needs a start and a finish")
	}
	return course, err
}
