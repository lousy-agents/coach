package linktarget

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

// One resolution follows as many links as Linux does, and reads as much link text as noshow reads.
const (
	maxLinks     = 40
	maxTextBytes = 4096
)

// Root resolves links of one folder.
type Root struct {
	path string
	info fs.FileInfo
}

// NewRoot takes the folder at path, which may itself be reached through links.
func NewRoot(path string) (Root, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Root{}, err
	}
	info, err := os.Stat(real)
	return Root{path: real, info: info}, err
}

// Inside returns the text to give for the link at name, a path from the root with "/" between its names, whose text is
// text. It reports true only for a link that an absolute path or a ".." takes out of the root on the way and that ends
// inside it, and then the result leads there without leaving. Any other link keeps its own text.
func (r Root) Inside(name, text string) (string, bool) {
	from := strings.Split(name, "/")
	folder := from[:len(from)-1]
	end, left, ok := r.follow(filepath.Join(r.path, filepath.Join(folder...)), text)
	if !ok || !left {
		return "", false
	}
	target, ok := r.below(end)
	if !ok {
		return "", false
	}
	relative := between(folder, target)
	if strings.HasSuffix(filepath.ToSlash(text), "/") {
		relative += "/"
	}
	return relative, true
}

// follow walks text from folder as the system does, and reports where it ends and whether it was ever outside the
// root. From the first name that is not there it only appends names, and gives up at a "..", which the system could
// not follow.
func (r Root) follow(folder, text string) (end string, left, ok bool) {
	walk := walk{root: r.path, at: folder}
	if !walk.enter(text) {
		return "", false, false
	}
	for len(walk.rest) > 0 {
		name := walk.rest[0]
		walk.rest = walk.rest[1:]
		if !walk.step(name) {
			return "", false, false
		}
	}
	return walk.at, walk.left, true
}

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

// below returns the names that lead from the root to path. It knows the root by the file it is, not by its spelling,
// so a root reached by another name, such as one in another case, is still the root.
func (r Root) below(path string) ([]string, bool) {
	var names []string
	for {
		if info, err := os.Stat(path); err == nil && os.SameFile(info, r.info) {
			slices.Reverse(names)
			return names, true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return nil, false
		}
		names, path = append(names, filepath.Base(path)), parent
	}
}

// between is the path from the folder to the target, both given as names from the root.
func between(folder, target []string) string {
	shared := 0
	for shared < len(folder) && shared < len(target) && folder[shared] == target[shared] {
		shared++
	}
	names := append(slices.Repeat([]string{".."}, len(folder)-shared), target[shared:]...)
	if len(names) == 0 {
		return "."
	}
	return strings.Join(names, "/")
}
