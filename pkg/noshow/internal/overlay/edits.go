package overlay

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
)

// remove notes that what is at name is deleted, if anything is.
func (t *tree) remove(name string) {
	real, _ := t.resolve(name, false)
	if _, err := t.look(real); errors.Is(err, fs.ErrNotExist) {
		return
	}
	if t.pending == nil {
		t.pending = map[string]bool{}
	}
	t.pending[real] = true
}

func (t *tree) settle() {
	t.removed, t.pending, t.changed = t.pending, nil, map[string]bool{}
	for real := range t.removed {
		t.changed[path.Dir(real)] = true
	}
}

// write puts content at the file that name leads to. It reports false where a folder is there, a file is above it, or
// another edit gives that file other content.
func (t *tree) write(name string, content []byte) bool {
	if t.place(name, content) {
		return true
	}
	if t.refused == nil {
		t.refused = map[string]bool{}
	}
	t.refused[name] = true
	return false
}

func (t *tree) place(name string, content []byte) bool {
	real, isInside := t.resolve(name, true)
	if !isInside {
		return true
	}
	if other, twice := t.written[real]; twice {
		return bytes.Equal(other, content)
	}
	if t.isFolder(real) || !t.makeFolder(real) {
		return false
	}
	if t.written == nil {
		t.written = map[string][]byte{}
	}
	t.written[real] = content
	return true
}
