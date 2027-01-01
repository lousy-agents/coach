// Package playlog keeps what was on the air, in a file for each hour.
package playlog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"example.com/airlog/internal/rota"
)

const folder = "log"

// ErrRecorded is returned for an hour that was recorded before.
var ErrRecorded = errors.New("the hour is recorded already")

// Log is the log in the folder of a station.
type Log struct {
	root *os.Root
}

// In returns the log in the folder of a station.
func In(root *os.Root) *Log {
	return &Log{root: root}
}

// Record writes what is on the air in an hour.
func (l *Log) Record(hour time.Time, entries []rota.Entry) (err error) {
	day := path.Join(folder, hour.Format(time.DateOnly))
	if err := l.root.MkdirAll(day, 0o750); err != nil {
		return err
	}
	name := path.Join(day, hour.Format("15")+".txt")
	file, err := l.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %s", ErrRecorded, name)
	}
	if err != nil {
		return err
	}
	defer func() {
		if err = errors.Join(err, file.Close()); err != nil {
			err = errors.Join(err, l.root.Remove(name))
		}
	}()
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "%s %s\n", e.Start.Format(time.TimeOnly), e.ID)
	}
	_, err = file.WriteString(b.String())
	return err
}

// Between returns what began from one moment up to, but not including, another,
// in order.
func (l *Log) Between(from, to time.Time) ([]rota.Play, error) {
	var plays []rota.Play
	for hour := from.Truncate(time.Hour); hour.Before(to); hour = hour.Add(time.Hour) {
		recorded, err := l.hour(hour)
		if err != nil {
			return nil, err
		}
		for _, p := range recorded {
			if !p.At.Before(from) && p.At.Before(to) {
				plays = append(plays, p)
			}
		}
	}
	return plays, nil
}

func (l *Log) hour(hour time.Time) ([]rota.Play, error) {
	day := hour.Format(time.DateOnly)
	name := path.Join(folder, day, hour.Format("15")+".txt")
	text, err := l.root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var plays []rota.Play
	for line := range strings.Lines(string(text)) {
		clock, id, ok := strings.Cut(strings.TrimSpace(line), " ")
		at, err := time.Parse(time.DateTime, day+" "+clock)
		if !ok || err != nil {
			return nil, fmt.Errorf("%s: %q is not a time and an id", name, strings.TrimSpace(line))
		}
		if !at.Truncate(time.Hour).Equal(hour) {
			return nil, fmt.Errorf("%s: %s is in another hour", name, clock)
		}
		plays = append(plays, rota.Play{At: at, ID: id})
	}
	return plays, nil
}
