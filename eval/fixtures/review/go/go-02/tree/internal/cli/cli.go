// Package cli understands the command line of tidebook.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/tidebook/internal/almanac"
	"example.com/tidebook/internal/render"
)

// UsageError says what is wrong with the command line.
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string { return e.Message }

func usagef(format string, args ...any) error {
	return &UsageError{Message: fmt.Sprintf(format, args...)}
}

// command is one question; it returns the answer as text.
type command struct {
	arguments string
	count     int
	run       func(book *almanac.Almanac, args []string) (string, error)
}

func commands() map[string]command {
	return map[string]command{
		"harbours": {"", 0, harbours},
		"day":      {"HARBOUR DATE", 2, day},
		"height":   {"HARBOUR DATE TIME", 3, height},
		"extremes": {"HARBOUR FROM TO", 3, extremes},
	}
}

// Run answers the question on the command line.
func Run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("tidebook", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	tables := flags.String("tables", "tables", "folder with the tide tables")
	if err := flags.Parse(args); err != nil {
		return usagef("%v", err)
	}
	if flags.NArg() == 0 {
		return usagef("a command is missing: harbours, day, height or extremes")
	}
	name, rest := flags.Arg(0), flags.Args()[1:]
	c, ok := commands()[name]
	if !ok {
		return usagef("unknown command %q", name)
	}
	if len(rest) != c.count {
		return usagef("usage: tidebook %s %s", name, c.arguments)
	}
	book, err := almanac.Load(os.DirFS(*tables))
	if err != nil {
		return err
	}
	text, err := c.run(book, rest)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, text)
	return err
}

func harbours(book *almanac.Almanac, _ []string) (string, error) {
	return render.Harbours(book.Harbours()), nil
}

func day(book *almanac.Almanac, args []string) (string, error) {
	h, err := book.Harbour(args[0])
	if err != nil {
		return "", err
	}
	date, err := parseDate(args[1])
	if err != nil {
		return "", err
	}
	return render.Day(h.Name, date, h.Tide.Between(date, date.AddDate(0, 0, 1))), nil
}

func height(book *almanac.Almanac, args []string) (string, error) {
	h, err := book.Harbour(args[0])
	if err != nil {
		return "", err
	}
	at, err := time.Parse("2006-01-02 15:04", args[1]+" "+args[2])
	if err != nil {
		return "", usagef("%q is not a date and time like 2026-03-01 14:05", args[1]+" "+args[2])
	}
	metres, rising, err := h.Tide.HeightAt(at)
	if err != nil {
		return "", fmt.Errorf("%s: %w", h.Name, err)
	}
	return render.Height(h.Name, at, metres, rising), nil
}

func extremes(book *almanac.Almanac, args []string) (string, error) {
	h, err := book.Harbour(args[0])
	if err != nil {
		return "", err
	}
	from, err := parseDate(args[1])
	if err != nil {
		return "", err
	}
	to, err := parseDate(args[2])
	if err != nil {
		return "", err
	}
	if to.Before(from) {
		return "", usagef("%s is before %s", args[2], args[1])
	}
	highest, lowest, err := h.Tide.Extremes(from, to.AddDate(0, 0, 1))
	if err != nil {
		return "", fmt.Errorf("%s: %w", h.Name, err)
	}
	return render.Extremes(highest, lowest), nil
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, usagef("%q is not a date like 2026-03-01", s)
	}
	return t, nil
}
