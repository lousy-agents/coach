package evalgen

import (
	"os"
	"path/filepath"
)

// checkoutRoot is the nearest directory at or above dir that holds the eval module, found through any symbolic link. A relative
// dir is made absolute first: the walk up ends at ".", so a relative start would never leave it.
func checkoutRoot(dir string) (string, bool) {
	if absolute, err := filepath.Abs(dir); err == nil {
		dir = absolute
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	for current := dir; filepath.Dir(current) != current; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, "eval", "go.mod")); err == nil {
			return current, true
		}
	}
	return "", false
}
