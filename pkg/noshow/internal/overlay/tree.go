package overlay

import (
	"io/fs"
	"path"
	"strings"
)

// tree is base with edits made to it, by the real path of what each changes.
type tree struct {
	base  fs.FS
	links fs.ReadLinkFS // nil when base cannot read symbolic links
	// maxLinks is how many links a path may lead through.
	maxLinks int
	// removed holds what is not there, with all below it, and pending what remove adds until settle, so that each deleted
	// path is found as base has it.
	removed map[string]bool
	pending map[string]bool
	written map[string][]byte
	// made holds the folders above what is written, each with the names the edits put in it.
	made map[string]map[string]bool
	// changed holds the folders that something is deleted from.
	changed map[string]bool
	// refused holds the paths of the edits that cannot be made.
	refused map[string]bool
}

// isRemoved reports a path that is deleted, or below one that is.
func (t *tree) isRemoved(real string) bool {
	if len(t.removed) == 0 {
		return false
	}
	for end := len(real); end > 0; end = strings.LastIndexByte(real[:end], '/') {
		if t.removed[real[:end]] {
			return true
		}
	}
	return false
}

// look returns what is at real, without following a link there.
func (t *tree) look(real string) (fs.FileInfo, error) {
	content, written := t.written[real]
	switch {
	case written:
		return editedInfo{name: path.Base(real), size: int64(len(content)), mode: editedFileMode}, nil
	case t.isRemoved(real):
		if t.made[real] == nil {
			return nil, fs.ErrNotExist
		}
	case t.links != nil:
		if info, err := known(t.links.Lstat(real)); err == nil || t.made[real] == nil {
			return info, err
		}
	default:
		if info, err := known(fs.Stat(t.base, real)); err == nil || t.made[real] == nil {
			return info, err
		}
	}
	return editedInfo{name: path.Base(real), mode: editedFolderMode}, nil
}

// known refuses the answer of a base that says neither what is there nor why it cannot tell.
func known(info fs.FileInfo, err error) (fs.FileInfo, error) {
	if info == nil && err == nil {
		return nil, fs.ErrInvalid
	}
	return info, err
}

// stat returns what is at the path that name leads to.
func (t *tree) stat(name string) (fs.FileInfo, error) {
	real, isInside := t.resolve(name, true)
	if !isInside {
		return known(fs.Stat(t.base, name))
	}
	info, err := t.look(real)
	if err != nil || real == name {
		return info, err
	}
	return linkedInfo{FileInfo: info, name: path.Base(name)}, nil
}

func (t *tree) readLink(real string) (string, error) {
	_, written := t.written[real]
	switch {
	case written:
		return "", fs.ErrInvalid
	case t.isRemoved(real):
		return "", fs.ErrNotExist
	}
	return t.links.ReadLink(real)
}
