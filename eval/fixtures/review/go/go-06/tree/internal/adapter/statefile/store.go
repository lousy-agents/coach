// Package statefile keeps the queue in a JSON file.
package statefile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"example.com/switchyard/internal/domain"
)

var ErrInUse = errors.New("the state file is in use by another switchyard")

// Store owns a state file for as long as it is open. The lock belongs to the
// process, so it also goes away when the process is killed.
type Store struct {
	path string
	lock *os.File

	mu sync.Mutex
}

// Open locks the state file. The file itself may not exist yet.
func Open(path string) (*Store, error) {
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open lock: %w", err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			err = ErrInUse
		}
		return nil, errors.Join(fmt.Errorf("lock %s: %w", path, err), lock.Close())
	}
	return &Store{path: path, lock: lock}, nil
}

func (s *Store) Close() error {
	return s.lock.Close()
}

func (s *Store) Load() (domain.Snapshot, error) {
	return Read(s.path)
}

// Read returns the last saved snapshot without taking the lock. Saving replaces
// the file in one step, so a reader never sees half of it.
func Read(path string) (domain.Snapshot, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Snapshot{}, nil
	}
	if err != nil {
		return domain.Snapshot{}, fmt.Errorf("read state: %w", err)
	}
	var snap domain.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return domain.Snapshot{}, fmt.Errorf("read state %s: %w", path, err)
	}
	return snap, nil
}

func (s *Store) Save(snap domain.Snapshot) error {
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.replace(append(data, '\n')); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	return nil
}

func (s *Store) replace(data []byte) error {
	next, err := os.CreateTemp(filepath.Dir(s.path), ".switchyard-state-*")
	if err != nil {
		return err
	}
	_, err = next.Write(data)
	if err == nil {
		err = next.Sync()
	}
	err = errors.Join(err, next.Close())
	if err == nil {
		err = os.Rename(next.Name(), s.path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(next.Name()))
	}
	return nil
}
