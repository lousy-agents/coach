// Package checklist reads the lists that observers write on their visits.
package checklist

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxCount = 1_000_000

// List is what one observer saw on one visit to a site.
type List struct {
	File     string
	Site     string
	Date     time.Time
	Observer string
	Counts   map[string]int // by species
}

// Species returns the names of the species on the list in order.
func (l List) Species() []string {
	return slices.Sorted(maps.Keys(l.Counts))
}

// Parse reads the text of a list.
func Parse(text string) (List, error) {
	l := List{Counts: map[string]int{}}
	number := 0
	for line := range strings.Lines(text) {
		number++
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var err error
		if key, value, ok := strings.Cut(line, ":"); ok {
			err = l.setHeader(strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value))
		} else {
			err = l.addCount(line)
		}
		if err != nil {
			return List{}, fmt.Errorf("line %d: %w", number, err)
		}
	}
	if l.Site == "" || l.Date.IsZero() {
		return List{}, errors.New("site or date is missing")
	}
	return l, nil
}

func (l *List) setHeader(key, value string) error {
	switch key {
	case "site":
		l.Site = canonical(value)
	case "observer":
		l.Observer = value
	case "date":
		date, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return fmt.Errorf("%q is not a date like 2026-01-05", value)
		}
		l.Date = date
	default:
		return fmt.Errorf("unknown entry %q", key)
	}
	return nil
}

// addCount reads a line like "Grey heron 2".
func (l *List) addCount(line string) error {
	i := strings.LastIndexFunc(line, unicode.IsSpace)
	if i < 0 {
		return fmt.Errorf("%q has no number", line)
	}
	_, size := utf8.DecodeRuneInString(line[i:])
	n, err := strconv.Atoi(line[i+size:])
	if err != nil || n < 0 || n > maxCount {
		return fmt.Errorf("%q is not a number of birds", line[i+size:])
	}
	name := canonical(line[:i])
	if n > maxCount-l.Counts[name] {
		return fmt.Errorf("too many birds: %s", name)
	}
	l.Counts[name] += n
	return nil
}

// canonical writes a name with single spaces and only the first letter in upper
// case, so that different spellings of observers meet.
func canonical(name string) string {
	name = strings.ToLower(strings.Join(strings.Fields(name), " "))
	first, size := utf8.DecodeRuneInString(name)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + name[size:]
}
