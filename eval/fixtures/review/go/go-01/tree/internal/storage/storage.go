// Package storage keeps a library in a JSON file that several people share.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"example.com/choirlib/internal/library"
)

// File is a library on disk.
type File struct {
	path string
	wait time.Duration
}

// Open returns the library file at path, which need not exist yet. A change
// waits for other changes as long as wait.
func Open(path string, wait time.Duration) *File {
	return &File{path: filepath.Clean(path), wait: wait}
}

// Load reads the library. A file that doesn't exist is an empty library.
func (f *File) Load() (*library.Library, error) {
	lib := &library.Library{}
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return lib, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, lib); err != nil {
		return nil, fmt.Errorf("%s is damaged: %w", f.path, err)
	}
	return lib, nil
}

// Update loads the library, lets change modify it and writes it back. Nothing
// is written if change returns an error.
func (f *File) Update(change func(*library.Library) error) (err error) {
	unlock, err := f.lock()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, unlock()) }()
	lib, err := f.Load()
	if err != nil {
		return err
	}
	if err := change(lib); err != nil {
		return err
	}
	data, err := json.MarshalIndent(lib, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(f.path, append(data, '\n'))
}

func (f *File) lock() (unlock func() error, err error) {
	name := f.path + ".lock"
	deadline := time.Now().Add(f.wait)
	for {
		file, err := os.OpenFile(filepath.Clean(name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			return func() error { return errors.Join(file.Close(), os.Remove(name)) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("somebody else is changing the library; if not, delete %s", name)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// writeFile replaces path in one step, so that readers see the old or the new
// content but never half of it.
func writeFile(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".choirlib-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmp.Name()))
		}
	}()
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
