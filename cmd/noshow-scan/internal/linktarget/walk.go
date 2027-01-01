package linktarget

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
)

// walk is one resolution under way.
type walk struct {
	root    Root
	at      string
	rest    []segment
	links   int
	bytes   int
	left    bool
	missing bool
	folder  bool
}

// segment is a name still to walk. Only a link of the repository is held to mayLookAt: a link elsewhere is this
// machine's own.
type segment struct {
	name         string
	ofRepository bool
}

func (w *walk) enter(text string, ofRepository bool) bool {
	parsed, ok := Parse(text, filepath.VolumeName(w.root.path), runtime.GOOS == "windows")
	if !ok {
		return false
	}
	if parsed.Start != "" {
		w.at, w.left = parsed.Start, true
	}
	w.folder = w.folder || parsed.Folder && len(w.rest) == 0
	next := make([]segment, len(parsed.Segments))
	for i, name := range parsed.Segments {
		next[i] = segment{name, ofRepository}
	}
	w.rest = slices.Concat(next, w.rest)
	w.links++
	w.bytes += len(text)
	return w.links <= maxLinks && w.bytes <= maxTextBytes
}

func (w *walk) step(to segment) bool {
	next := filepath.Join(w.at, to.name)
	if to.name == ".." {
		next = filepath.Dir(w.at)
	}
	switch {
	case to.ofRepository && !w.root.mayLookAt(next):
		return false
	case to.name == "..":
		// From inside the root, ".." gets out only by reaching a folder above it.
		w.left = w.left || len(next) < len(w.root.path)
		w.at = next
		return !w.missing
	case w.missing:
		w.at = next
		return true
	}
	return w.look(next)
}

// look steps onto next, which is there or not, or is a link to walk in turn.
func (w *walk) look(next string) bool {
	info, err := os.Lstat(next)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		w.at, w.missing = next, true
	case err != nil:
		return false
	case info.Mode()&fs.ModeSymlink != 0:
		text, err := os.Readlink(next)
		return err == nil && w.enter(text, within(next, w.root.path))
	case info.Mode()&fs.ModeIrregular != 0:
		return false
	default:
		w.at, w.missing = next, !info.IsDir() && len(w.rest) > 0
	}
	return true
}
