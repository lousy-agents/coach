// Package console understands the command line of airlog.
package console

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"example.com/airlog/internal/music"
	"example.com/airlog/internal/playlog"
	"example.com/airlog/internal/rota"
)

// memory is how far back a plan looks for what was played.
const memory = 14 * 24 * time.Hour

var errUsage = errors.New("usage: airlog DIR songs|plan|record|played [ARGUMENTS]")

// Main executes a command and returns the exit code.
func Main(args []string, out, errOut io.Writer) int {
	text, err := execute(args)
	if err == nil {
		_, err = io.WriteString(out, text)
	}
	if err == nil {
		return 0
	}
	// Nothing is left to do if even the message cannot be written.
	_, _ = fmt.Fprintln(errOut, "airlog:", err)
	if errors.Is(err, errUsage) {
		return 2
	}
	return 1
}

// station is the folder of a station with its songs.
type station struct {
	root  *os.Root
	songs []music.Song
	log   *playlog.Log
}

func execute(args []string) (text string, err error) {
	if len(args) < 2 {
		return "", errUsage
	}
	root, err := os.OpenRoot(args[0])
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	s := &station{root: root, log: playlog.In(root)}
	if s.songs, err = readSongs(root); err != nil {
		return "", fmt.Errorf("songs.csv: %w", err)
	}
	command, rest := args[1], args[2:]
	switch {
	case command == "songs":
		return formatSongs(music.Search(s.songs, rest)), nil
	case command == "plan" && len(rest) == 2:
		_, plan, err := s.plan(rest[0], rest[1])
		return formatPlan(plan), err
	case command == "record" && len(rest) == 2:
		return s.record(rest[0], rest[1])
	case command == "played" && len(rest) == 2:
		return s.played(rest[0], rest[1])
	}
	return "", fmt.Errorf("unknown command or wrong number of arguments: %s; %w", command, errUsage)
}

func readSongs(root *os.Root) (songs []music.Song, err error) {
	file, err := root.Open("songs.csv")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return music.Read(file)
}

func parseDay(s string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is not a date like 2026-05-04; %w", s, errUsage)
	}
	return day, nil
}

func (s *station) plan(date, clock string) (hour time.Time, plan []rota.Entry, err error) {
	day, err := parseDay(date)
	if err != nil {
		return hour, nil, err
	}
	h, err := strconv.Atoi(clock)
	if err != nil || h < 0 || h > 23 {
		return hour, nil, fmt.Errorf("%q is not an hour from 0 to 23; %w", clock, errUsage)
	}
	hour = day.Add(time.Duration(h) * time.Hour)
	history, err := s.log.Between(hour.Add(-memory), hour)
	if err != nil {
		return hour, nil, err
	}
	return hour, rota.Plan(s.songs, history, hour, time.Hour), nil
}

func (s *station) record(date, clock string) (string, error) {
	hour, plan, err := s.plan(date, clock)
	if err != nil {
		return "", err
	}
	if err := s.log.Record(hour, plan); err != nil {
		return "", err
	}
	return formatPlan(plan), nil
}

func (s *station) played(from, to string) (string, error) {
	first, err := parseDay(from)
	if err != nil {
		return "", err
	}
	last, err := parseDay(to)
	if err != nil {
		return "", err
	}
	if last.Before(first) {
		return "", fmt.Errorf("%s is before %s; %w", to, from, errUsage)
	}
	plays, err := s.log.Between(first, last.AddDate(0, 0, 1))
	if err != nil {
		return "", err
	}
	return formatCounts(s.songs, plays), nil
}
