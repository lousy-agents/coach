// Package timing reads the folder of a race.
package timing

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/racebook/internal/race"
)

// Load reads runners and course, and then the files of all gates at once.
func Load(files fs.FS) (*race.Race, error) {
	runners, err := readFile(files, "runners.csv", parseRunners)
	if err != nil {
		return nil, err
	}
	course, err := readFile(files, "course.txt", parseCourse)
	if err != nil {
		return nil, err
	}
	reads := make([]map[int]time.Duration, len(course))
	errs := make([]error, len(course))
	var wg sync.WaitGroup
	for i, gate := range course {
		keep := earliest
		if i == 0 {
			keep = latest
		}
		wg.Go(func() {
			reads[i], errs[i] = readFile(files, gate.File, func(r io.Reader) (map[int]time.Duration, error) {
				return parseReads(r, keep)
			})
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return race.New(course, runners, reads), nil
}

func earliest(a, b time.Duration) time.Duration { return min(a, b) }
func latest(a, b time.Duration) time.Duration   { return max(a, b) }

func readFile[T any](files fs.FS, name string, parse func(io.Reader) (T, error)) (content T, err error) {
	file, err := files.Open(name)
	if err != nil {
		return content, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	content, err = parse(file)
	if err != nil {
		return content, fmt.Errorf("%s: %w", name, err)
	}
	return content, nil
}

// eachLine calls use with the fields of every line that isn't empty.
func eachLine(r io.Reader, use func(fields []string) error) error {
	lines := bufio.NewScanner(r)
	for number := 1; lines.Scan(); number++ {
		fields := strings.Fields(lines.Text())
		if len(fields) == 0 {
			continue
		}
		if err := use(fields); err != nil {
			return fmt.Errorf("line %d: %w", number, err)
		}
	}
	return lines.Err()
}

// parseReads reads lines like "117 09:30:02.4". Of several reads of a chip it
// keeps one.
func parseReads(r io.Reader, keep func(a, b time.Duration) time.Duration) (map[int]time.Duration, error) {
	reads := map[int]time.Duration{}
	err := eachLine(r, func(fields []string) error {
		if len(fields) != 2 {
			return errors.New("want a bib and a time")
		}
		bib, err := strconv.Atoi(fields[0])
		if err != nil {
			return fmt.Errorf("%q is not a bib", fields[0])
		}
		at, err := time.Parse("15:04:05", fields[1])
		if err != nil {
			return fmt.Errorf("%q is not a time of day", fields[1])
		}
		since := at.Sub(at.Truncate(24 * time.Hour))
		if other, ok := reads[bib]; ok {
			since = keep(since, other)
		}
		reads[bib] = since
		return nil
	})
	return reads, err
}
