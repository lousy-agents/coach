package projectmodel

import (
	"io/fs"
	"path"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

// goLayerHasPackage reports whether a Go package with a non-test source file
// sits under layer's prefixes in the analysed program: below one of roots (the
// whole snapshot when there are none), skipping what the go tool ignores. It
// holds whether or not the package declares a function.
func goLayerHasPackage(snapshot fs.FS, layer BypassLayer, roots []string) bool {
	if len(roots) == 0 {
		roots = []string{"."}
	}
	for _, root := range roots {
		if rootHasLayerPackage(snapshot, path.Clean(root), layer) {
			return true
		}
	}
	return false
}

func rootHasLayerPackage(snapshot fs.FS, root string, layer BypassLayer) bool {
	found := false
	_ = fs.WalkDir(snapshot, root, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case entry.IsDir():
			return skipDirectory(root, name, entry)
		case isGoSource(name) && domain.AnyLayerPrefixContains(layer.Prefixes, path.Dir(name)):
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// skipDirectory skips what the go tool ignores: a directory whose name starts
// with . or _, vendor and testdata. The root itself is never skipped.
func skipDirectory(root, name string, entry fs.DirEntry) error {
	base := entry.Name()
	if name != root && (strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") || base == "vendor" || base == "testdata") {
		return fs.SkipDir
	}
	return nil
}

func isGoSource(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}
