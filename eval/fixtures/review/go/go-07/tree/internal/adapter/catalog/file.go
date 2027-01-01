// Package catalog keeps an index in a JSON file.
package catalog

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"example.com/readingroom/internal/domain"
)

// version changes when an older index can no longer be used.
const version = 1

var ErrOldIndex = errors.New("the index was written by another version, build it again")

type content struct {
	Version int           `json:"version"`
	Index   *domain.Index `json:"index"`
}

// File is a saved index.
type File struct {
	Path string
}

// Save puts the index in the place of the one that was there. The old index
// stays when anything goes wrong.
func (f File) Save(index *domain.Index) error {
	if f.Path == "" {
		return errors.New("save index: no file name")
	}
	draft, err := os.CreateTemp(filepath.Dir(f.Path), filepath.Base(f.Path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("save index: %w", err)
	}
	if err := writeTo(draft, index); err != nil {
		return fmt.Errorf("save index: %w", errors.Join(err, os.Remove(draft.Name())))
	}
	if err := os.Rename(draft.Name(), f.Path); err != nil {
		return fmt.Errorf("save index: %w", errors.Join(err, os.Remove(draft.Name())))
	}
	return nil
}

// writeTo encodes the index and closes the file, also after an error.
func writeTo(file *os.File, index *domain.Index) error {
	out := bufio.NewWriter(file)
	err := json.NewEncoder(out).Encode(content{Version: version, Index: index})
	if err == nil {
		err = out.Flush()
	}
	return errors.Join(err, file.Close())
}

func (f File) Load() (*domain.Index, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("load index: %w", err)
	}
	var saved struct {
		Version int             `json:"version"`
		Index   json.RawMessage `json:"index"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, fmt.Errorf("load index %s: %w", f.Path, err)
	}
	if saved.Version != version {
		return nil, fmt.Errorf("load index %s: %w", f.Path, ErrOldIndex)
	}
	index := domain.NewIndex()
	if err := json.Unmarshal(saved.Index, index); err != nil {
		return nil, fmt.Errorf("load index %s: %w", f.Path, err)
	}
	return index, nil
}
