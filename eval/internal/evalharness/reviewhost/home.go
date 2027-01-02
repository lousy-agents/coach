package reviewhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"
)

// Home is the study's directory on the owner's computer, outside every repository.
type Home string

func (h Home) path(parts ...string) string {
	return filepath.Join(append([]string{string(h)}, parts...)...)
}

func (h Home) TokenFile() string  { return h.path("token") }
func (h Home) TermsFile() string  { return h.path("private-terms.txt") }
func (h Home) CacheDir() string   { return h.path("cache") }
func (h Home) recordsDir() string { return h.path("records") }
func (h Home) stateFile() string  { return h.path("state", "state.json") }
func (h Home) frozenFile() string { return h.path("state", "protocol.json") }

// resultsClone is one per study, because the branches have nothing in common.
func (h Home) resultsClone(study Study) string { return h.path("results-" + study.Name) }
func (h Home) studyClone() string              { return h.path("study") }
func (h Home) unsavedDir() string              { return h.path("held", "unsaved") }
func (h Home) held(phase string) string        { return h.path("held", phase) }

// Lock keeps a second runner out. It is beside the state, which --fresh moves. The system lets go of it when the process ends, however it ends.
func (h Home) Lock() (release func(), err error) {
	if err := os.MkdirAll(string(h), 0o700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(h.path("lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, errors.Join(errors.New("the study is already running on this computer"), file.Close())
	}
	return func() { _ = file.Close() }, nil
}

// replaceFile writes a file so that a crash leaves the old one or the new one, never half of one.
func replaceFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	next, err := os.CreateTemp(filepath.Dir(path), ".next-*")
	if err != nil {
		return err
	}
	_, err = next.Write(data)
	err = errors.Join(err, next.Sync(), next.Close())
	if err == nil {
		err = os.Rename(next.Name(), path)
	}
	if err != nil {
		_ = os.Remove(next.Name())
	}
	return err
}

func readState(path string) (state, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return state{}, false, nil
	}
	var read state
	if err == nil {
		err = json.Unmarshal(data, &read)
	}
	if err != nil {
		return state{}, false, fmt.Errorf("the saved state of the run cannot be read: %w", err)
	}
	return read, true, nil
}

func appendFile(path, text string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	return errors.Join(err, file.Close())
}

// earlierRuns adds up what the runs in "earlier" have used of a permission. Its totals hold for all runs together.
func (h Home) earlierRuns(permission Permission) (state, error) {
	sum := state{Blocks: map[string]map[string][]attempt{}}
	files, err := filepath.Glob(h.path("earlier", "*", "state", "state.json"))
	if err != nil {
		return sum, err
	}
	for _, file := range files {
		run, _, err := readState(file)
		if err != nil {
			return sum, err
		}
		if !run.Permission.sameGrant(permission) {
			continue
		}
		sum.ActiveSeconds += run.ActiveSeconds
		for phase, blocks := range run.Blocks {
			sum.Blocks[file+phase] = blocks
		}
	}
	return sum, nil
}

func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// putAside moves an earlier run out of the way, whole. The token, the word list and the caches stay.
func (h Home) putAside(now time.Time) error {
	aside := h.path("earlier", now.UTC().Format("20060102-150405"))
	// state is last: while it is there, a start that was cut off in the middle knows that it has to do this again.
	for _, name := range []string{"records", "held", "state"} {
		if _, err := os.Stat(h.path(name)); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.MkdirAll(aside, 0o700); err != nil {
			return err
		}
		if err := os.Rename(h.path(name), filepath.Join(aside, name)); err != nil {
			return err
		}
	}
	return nil
}
