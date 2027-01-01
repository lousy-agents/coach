// Package history keeps past comparisons as files in a folder.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example.com/ferrytimes/internal/domain"
)

// History writes one file for each comparison.
type History struct {
	Dir string
	Now func() time.Time
}

type entry struct {
	ComparedAt time.Time       `json:"compared_at"`
	Changes    []domain.Change `json:"changes"`
}

// Save adds a comparison to the folder, which is made if it does not exist.
func (h History) Save(changes []domain.Change) error {
	at := h.Now().UTC()
	text, err := json.MarshalIndent(entry{ComparedAt: at, Changes: changes}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(h.Dir, 0o755); err != nil {
		return err
	}
	return h.publish(at.Format("2006-01-02T150405.000000000Z")+".json", text)
}

// publish makes the finished text appear under name. A link, unlike a rename,
// fails when the name is taken, so an earlier comparison is never lost.
func (h History) publish(name string, text []byte) error {
	draft, err := os.CreateTemp(h.Dir, ".draft-*")
	if err != nil {
		return err
	}
	_, writeErr := draft.Write(text)
	if err := errors.Join(writeErr, draft.Close()); err != nil {
		return errors.Join(err, os.Remove(draft.Name()))
	}
	if err := os.Link(draft.Name(), filepath.Join(h.Dir, name)); err != nil {
		return errors.Join(fmt.Errorf("add %s: %w", name, err), os.Remove(draft.Name()))
	}
	return os.Remove(draft.Name())
}
