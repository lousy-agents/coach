// Package records keeps the appointments in memory and in a file.
package records

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"example.com/clinicd/internal/practice"
)

// Store is the records of the clinic. It is safe for concurrent use.
type Store struct {
	file string

	mu  sync.RWMutex
	now state
}

// state is all records at one moment, in the form of the file.
type state struct {
	LastID int                          `json:"last_id"`
	Booked map[int]practice.Appointment `json:"booked"`
}

// Open reads the file, which need not exist yet.
func Open(file string) (*Store, error) {
	s := &Store{file: filepath.Clean(file), now: state{Booked: map[int]practice.Appointment{}}}
	data, err := os.ReadFile(s.file)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.now); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return s, nil
}

// View calls read with the records as they are.
func (s *Store) View(read func(practice.Reader) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return read(&s.now)
}

// Update calls change with a copy of the records, which replaces the records
// once it is on disk.
func (s *Store) Update(change func(practice.Writer) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.now.clone()
	if err := change(&next); err != nil {
		return err
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := replaceFile(s.file, data); err != nil {
		return fmt.Errorf("saving the records: %w", err)
	}
	s.now = next
	return nil
}

func replaceFile(name string, data []byte) error {
	temporary := name + ".new"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return errors.Join(err, os.Remove(temporary))
	}
	return os.Rename(temporary, name)
}

func (s *state) clone() state {
	next := *s
	next.Booked = maps.Clone(s.Booked)
	return next
}

func (s *state) Appointments(match func(practice.Appointment) bool) []practice.Appointment {
	found := []practice.Appointment{}
	for _, a := range s.Booked {
		if match(a) {
			found = append(found, a)
		}
	}
	slices.SortFunc(found, func(a, b practice.Appointment) int {
		return cmp.Or(a.Start.Compare(b.Start), cmp.Compare(a.ID, b.ID))
	})
	return found
}

func (s *state) AddAppointment(a practice.Appointment) practice.Appointment {
	s.LastID++
	a.ID = s.LastID
	s.Booked[a.ID] = a
	return a
}

func (s *state) RemoveAppointment(id int) {
	delete(s.Booked, id)
}
