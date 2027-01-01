package linktarget

import (
	"io/fs"
	"os"
	"path/filepath"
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
