package overlay

import (
	"errors"
	"io/fs"
	"path"
	"slices"
)

// keptIn returns what base lists in real that the edits neither delete nor write.
func (t *tree) keptIn(real string) ([]fs.DirEntry, error) {
	if t.isRemoved(real) {
		return nil, nil
	}
	listed, err := fs.ReadDir(t.base, real)
	if err != nil {
		if t.made[real] != nil && errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(listed), func(entry fs.DirEntry) bool { return entry != nil && t.replaces(path.Join(real, entry.Name())) }), nil
}

// replaces reports a file that an edit writes, or a path that one deletes.
func (t *tree) replaces(real string) bool {
	_, written := t.written[real]
	return written || t.removed[real]
}
