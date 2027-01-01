package linktarget

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// One resolution follows as many links as Linux does, and reads as much link text as noshow reads.
const (
	maxLinks     = 40
	maxTextBytes = 4096
)

// Root resolves links of one folder.
type Root struct {
	path string
	// spelled is the path as the caller gave it, which may lead through other links.
	spelled string
	info    fs.FileInfo
}

// NewRoot takes the folder at path, which may itself be reached through links.
func NewRoot(path string) (Root, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Root{}, err
	}
	info, err := os.Stat(real)
	return Root{path: real, spelled: filepath.Clean(path), info: info}, err
}

// Inside returns the text to give for the link at name, a path from the root with "/" between its names, whose text is
// text. It reports true only for a link that an absolute path or a ".." takes out of the root on the way and that ends
// inside it, and then the result leads there without leaving. Any other link keeps its own text.
func (r Root) Inside(name, text string) (string, bool) {
	from := strings.Split(name, "/")
	folder := from[:len(from)-1]
	walked, ok := r.follow(filepath.Join(r.path, filepath.Join(folder...)), text)
	if !ok || !walked.left {
		return "", false
	}
	target, ok := r.below(walked.at)
	if !ok {
		return "", false
	}
	relative := between(folder, target)
	if walked.folder {
		relative += "/"
	}
	return relative, true
}

// follow walks text from folder as the system does. From the first name that is not there it only appends names, and
// gives up at a "..", which the system could not follow.
func (r Root) follow(folder, text string) (walk, bool) {
	under := walk{root: r, at: folder}
	if !under.enter(text, true) {
		return walk{}, false
	}
	for len(under.rest) > 0 {
		next := under.rest[0]
		under.rest = under.rest[1:]
		if !under.step(next) {
			return walk{}, false
		}
	}
	return under, !under.folder || under.missing || isFolder(under.at)
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// mayLookAt says whether a link of the repository may name path: something in the root, or a folder on the way to it.
// Anything else would let a link ask what this machine holds, or have it mounted from the network.
func (r Root) mayLookAt(path string) bool {
	return within(path, r.path) || within(r.path, path) || within(r.spelled, path)
}

// within says whether path is folder or lies below it.
func within(path, folder string) bool {
	if runtime.GOOS == "windows" {
		path, folder = strings.ToLower(path), strings.ToLower(folder)
	}
	rest, found := strings.CutPrefix(path, folder)
	return found && (rest == "" || strings.HasPrefix(rest, string(filepath.Separator)) || strings.HasSuffix(folder, string(filepath.Separator)))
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
