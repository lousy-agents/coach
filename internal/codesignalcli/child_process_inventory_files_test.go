package codesignalcli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// toolingTrees are trees of test support and build tooling, which are not the product and may start programs freely.
var toolingTrees = []string{"cmd/acceptance-ci-env/", "cmd/thinproof-preflight/", "internal/tstestutil/", "internal/codesignalcli/internal/gitfixture/", "pkg/projectmodel/testdata/"}

func isToolingFile(file string) bool {
	for _, prefix := range toolingTrees {
		if strings.HasPrefix(file, prefix) {
			return true
		}
	}
	return false
}

func isProductionGoFile(entry fs.DirEntry) bool {
	name := entry.Name()
	return !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

func isSkippedTree(entry fs.DirEntry) bool {
	return entry.IsDir() && (entry.Name() == "testdata" || entry.Name() == "node_modules")
}

// productionFilesMatching is the module-relative path of each production Go file whose text matches pattern.
func productionFilesMatching(t *testing.T, pattern *regexp.Regexp) []string {
	t.Helper()
	root := moduleRoot(t)
	var matching []string
	for _, top := range []string{"cmd", "internal", "pkg"} {
		walk := func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if isSkippedTree(entry) {
				return fs.SkipDir
			}
			if !isProductionGoFile(entry) {
				return nil
			}
			data, readErr := os.ReadFile(path)
			if readErr == nil && pattern.Match(data) {
				relative, _ := filepath.Rel(root, path)
				matching = append(matching, filepath.ToSlash(relative))
			}
			return readErr
		}
		if err := filepath.WalkDir(filepath.Join(root, top), walk); err != nil {
			t.Fatal(err)
		}
	}
	return matching
}
