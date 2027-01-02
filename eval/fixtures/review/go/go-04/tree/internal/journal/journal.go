// Package journal keeps the events of a studio in a folder.
package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"example.com/kilnbook/internal/pottery"
	"example.com/kilnbook/internal/studio"
)

const (
	membersFile = "members.txt"
	eventsFile  = "journal.jsonl"
	lockFile    = "journal.lock"
	patience    = 5 * time.Second
)

// Folder is the folder of a studio.
type Folder struct {
	root *os.Root
}

// In returns the journal in the folder of a studio.
func In(root *os.Root) *Folder {
	return &Folder{root: root}
}

// Members reads the list of members.
func (f *Folder) Members() ([]pottery.Member, error) {
	text, err := f.root.ReadFile(membersFile)
	if err != nil {
		return nil, err
	}
	return pottery.ParseMembers(string(text))
}

// Events reads all events. A studio without a journal has none.
func (f *Folder) Events() ([]studio.Event, error) {
	data, err := f.root.ReadFile(eventsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var events []studio.Event
	number := 0
	for line := range bytes.Lines(data) {
		number++
		var e studio.Event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("%s, line %d: %w", eventsFile, number, err)
		}
		events = append(events, e)
	}
	return events, nil
}

// Append adds the event that next returns to the journal.
func (f *Folder) Append(next func(past []studio.Event) (studio.Event, error)) (err error) {
	if err := f.lock(); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.root.Remove(lockFile)) }()
	past, err := f.Events()
	if err != nil {
		return err
	}
	event, err := next(past)
	if err != nil {
		return err
	}
	line, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return f.write(append(line, '\n'))
}

func (f *Folder) write(line []byte) (err error) {
	file, err := f.root.OpenFile(eventsFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if _, err = file.Write(line); err == nil {
		err = file.Sync()
	}
	if err != nil {
		// Half a line would make the whole journal unreadable.
		return errors.Join(err, file.Truncate(info.Size()))
	}
	return nil
}

func (f *Folder) lock() error {
	deadline := time.Now().Add(patience)
	for {
		err := f.root.Mkdir(lockFile, 0o700)
		if !errors.Is(err, fs.ErrExist) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("somebody else is writing; if not, delete %s", lockFile)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
