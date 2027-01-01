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
	root    string
	at      string
	rest    []string
	links   int
	bytes   int
	left    bool
	missing bool
}

func (w *walk) enter(text string) bool {
	parsed, ok := Parse(text, filepath.VolumeName(w.root), runtime.GOOS == "windows")
	if !ok {
		return false
	}
	if parsed.Start != "" {
		w.at, w.left = parsed.Start, true
	}
	w.rest = slices.Concat(parsed.Segments, w.rest)
	w.links++
	w.bytes += len(text)
	return w.links <= maxLinks && w.bytes <= maxTextBytes
}

func (w *walk) step(name string) bool {
	if name == ".." {
		w.at = filepath.Dir(w.at)
		// From inside the root, ".." gets out only by reaching a folder above it.
		w.left = w.left || len(w.at) < len(w.root)
		return !w.missing
	}
	next := filepath.Join(w.at, name)
	if w.missing {
		w.at = next
		return true
	}
	info, err := os.Lstat(next)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		w.at, w.missing = next, true
	case err != nil:
		return false
	case info.Mode()&fs.ModeSymlink != 0:
		text, err := os.Readlink(next)
		return err == nil && w.enter(text)
	case info.Mode()&fs.ModeIrregular != 0:
		return false
	default:
		w.at, w.missing = next, !info.IsDir() && len(w.rest) > 0
	}
	return true
}
