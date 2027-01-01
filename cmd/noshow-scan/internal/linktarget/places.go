package linktarget

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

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
