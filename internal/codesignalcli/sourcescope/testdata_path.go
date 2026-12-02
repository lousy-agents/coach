package sourcescope

import (
	"path"
	"strings"
)

// isUnderTestdata is whether a directory of the repository-relative path is named testdata. The Go tool and the project
// analysis both leave such a directory out, so source scope does too: its code is a fixture or a sample, not the
// repository's own.
func isUnderTestdata(filePath string) bool {
	for _, directory := range strings.Split(path.Dir(filePath), "/") {
		if directory == "testdata" {
			return true
		}
	}
	return false
}
