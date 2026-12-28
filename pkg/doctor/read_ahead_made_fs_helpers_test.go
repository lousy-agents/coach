package doctor_test

import (
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"testing/fstest"
	"time"
)

// madeFS lists folders that a function makes up, so that a spec can have very many of them, and holds one listing back
// while a spec looks at what the readers do meanwhile.
type madeFS struct {
	// ignore is the text of the root's .gitignore, and ignores that of the ones in other folders, by path.
	ignore  string
	ignores map[string]string
	entries func(folder string) []fs.DirEntry
	// inside, when set, runs in the listing of a folder and in the opening of a file.
	inside func(folder string)
	// held is the folder whose listing waits until enough reports true for the folders listed so far, or for heldFor.
	held   string
	enough func(listed []string) bool

	mu             sync.Mutex
	listed, opened []string
	// before and meanwhile are the folders listed when held was asked for, and while it waited.
	before, meanwhile []string
}

// heldFor ends the wait for a listing that never comes.
const heldFor = 300 * time.Millisecond

func (m *madeFS) Open(name string) (fs.File, error) {
	m.mu.Lock()
	m.opened = append(m.opened, name)
	m.mu.Unlock()
	if m.inside != nil {
		m.inside(name)
	}
	text, found := m.ignores[name]
	if name == ".gitignore" {
		text, found = m.ignore, m.ignore != ""
	}
	if found {
		return fstest.MapFS{name: {Data: []byte(text)}}.Open(name)
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

func (m *madeFS) ReadDir(name string) ([]fs.DirEntry, error) {
	m.mu.Lock()
	before := len(m.listed)
	m.listed = append(m.listed, name)
	m.mu.Unlock()
	if m.inside != nil {
		m.inside(name)
	}
	if name == m.held {
		m.hold(before)
	}
	return m.entries(name), nil
}

func (m *madeFS) hold(before int) {
	for end := time.Now().Add(heldFor); time.Now().Before(end) && !m.isEnough(); {
		time.Sleep(time.Millisecond)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.before, m.meanwhile = m.listed[:before:before], m.listed[before+1:len(m.listed):len(m.listed)]
}

func (m *madeFS) isEnough() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.enough != nil && m.enough(m.listed)
}

// madeOf is a madeFS whose listings are in folders, each entry a name with a "/" behind that of a folder.
func madeOf(folders map[string][]string) *madeFS {
	return &madeFS{entries: func(folder string) []fs.DirEntry { return madeEntries(folders[folder]...) }}
}

func madeEntries(names ...string) []fs.DirEntry {
	entries := make([]fs.DirEntry, 0, len(names))
	for _, name := range names {
		info := indexedInfo{name: strings.TrimSuffix(name, "/")}
		if info.name != name {
			info.mode = fs.ModeDir
		}
		entries = append(entries, fs.FileInfoToDirEntry(info))
	}
	return entries
}

// namesWith is count names that begin with prefix and end with suffix, in order.
func namesWith(prefix string, count int, suffix string) []string {
	names := make([]string, 0, count)
	for i := range count {
		names = append(names, fmt.Sprintf("%s%06d%s", prefix, i, suffix))
	}
	return names
}
