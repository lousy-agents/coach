// Package almanac reads a folder of tide tables.
package almanac

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"example.com/tidebook/internal/tide"
)

const ending = ".tide"

// Harbour is a place with its tide table.
type Harbour struct {
	Key  string // the file name without its ending, in lower case
	Name string
	Tide tide.Series
}

// Almanac is all harbours that have a table.
type Almanac struct {
	harbours map[string]Harbour
}

// Load reads all tables below the root of a file system. It reports every file
// that it can't read, not only the first.
func Load(files fs.FS) (*Almanac, error) {
	names, err := tables(files)
	if err != nil {
		return nil, err
	}
	harbours := make([]Harbour, len(names))
	errs := make([]error, len(names))
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			harbours[i], errs[i] = readHarbour(files, name)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	a := &Almanac{harbours: make(map[string]Harbour, len(harbours))}
	for i, h := range harbours {
		if _, ok := a.harbours[h.Key]; ok {
			return nil, fmt.Errorf("%s: there is another table for %s", names[i], h.Key)
		}
		a.harbours[h.Key] = h
	}
	return a, nil
}

func tables(files fs.FS) ([]string, error) {
	var names []string
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && path.Ext(name) == ending {
			names = append(names, name)
		}
		return nil
	})
	if err == nil && len(names) == 0 {
		err = errors.New("there are no tide tables in the folder")
	}
	return names, err
}

func readHarbour(files fs.FS, name string) (Harbour, error) {
	text, err := fs.ReadFile(files, name)
	if err != nil {
		return Harbour{}, err
	}
	h, err := parseHarbour(string(text))
	if err != nil {
		return Harbour{}, fmt.Errorf("%s: %w", name, err)
	}
	h.Key = strings.ToLower(strings.TrimSuffix(path.Base(name), ending))
	if h.Name == "" {
		h.Name = h.Key
	}
	return h, nil
}

// Harbour finds a harbour by its key in upper or lower case.
func (a *Almanac) Harbour(key string) (Harbour, error) {
	h, ok := a.harbours[strings.ToLower(key)]
	if !ok {
		return Harbour{}, fmt.Errorf("there is no table for %q", key)
	}
	return h, nil
}

// Harbours returns all harbours in the order of their keys.
func (a *Almanac) Harbours() []Harbour {
	var all []Harbour
	for _, key := range slices.Sorted(maps.Keys(a.harbours)) {
		all = append(all, a.harbours[key])
	}
	return all
}
