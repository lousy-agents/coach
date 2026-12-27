package overlay

import (
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
)

// isEdited reports a folder whose listing the edits change.
func (t *tree) isEdited(real string) bool {
	return t.made[real] != nil || t.changed[real] && !t.isRemoved(real)
}

// list returns the entries of the folder that name leads to, in the order of their names.
func (t *tree) list(name string) ([]fs.DirEntry, error) {
	real, isInside := t.resolve(name, true)
	switch _, written := t.written[real]; {
	case !isInside:
		return fs.ReadDir(t.base, name)
	case written:
		return nil, fs.ErrInvalid
	case !t.isEdited(real) && t.isRemoved(real):
		return nil, fs.ErrNotExist
	case !t.isEdited(real):
		return fs.ReadDir(t.base, real)
	}
	entries, err := t.keptIn(real)
	if err != nil {
		return nil, err
	}
	if entries, err = t.withMade(real, entries); err != nil {
		return nil, err
	}
	slices.SortStableFunc(entries, compareEntries)
	return entries, nil
}

// withMade adds to entries, what base lists in real, what the edits put there.
func (t *tree) withMade(real string, entries []fs.DirEntry) ([]fs.DirEntry, error) {
	listed := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry != nil {
			listed[entry.Name()] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(t.made[real])) {
		if listed[name] {
			continue
		}
		info, err := t.look(path.Join(real, name))
		if err != nil {
			return nil, err
		}
		entries = append(entries, fs.FileInfoToDirEntry(info))
	}
	return entries, nil
}

func compareEntries(a, b fs.DirEntry) int {
	if a == nil || b == nil {
		return 0
	}
	return strings.Compare(a.Name(), b.Name())
}
