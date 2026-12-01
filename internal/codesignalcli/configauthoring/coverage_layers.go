package configauthoring

import (
	"path"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
)

// matchingSourceFiles returns the files under one of layer's prefixes, in the order given. A prefix that cleans to "."
// is the repository root, so it holds every file.
func matchingSourceFiles(layer projectconfig.Layer, files []string) []string {
	var matched []string
	for _, file := range files {
		if underAnyPrefix(file, layer.Prefixes) {
			matched = append(matched, file)
		}
	}
	return matched
}

func underAnyPrefix(file string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if coversFile(path.Clean(prefix), file) {
			return true
		}
	}
	return false
}

func coversFile(dir, file string) bool {
	return dir == "." || file == dir || strings.HasPrefix(file, dir+"/")
}
