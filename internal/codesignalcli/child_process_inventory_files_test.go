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

// productionScan collects the module-relative path of each production Go file whose text matches a pattern.
type productionScan struct {
	root     string
	pattern  *regexp.Regexp
	matching []string
}

func (scan *productionScan) visit(path string, entry fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if isSkippedTree(entry) {
		return fs.SkipDir
	}
	if isProductionGoFile(entry) {
		return scan.record(path)
	}
	return nil
}

func (scan *productionScan) record(path string) error {
	data, err := os.ReadFile(path)
	if err != nil || !scan.pattern.Match(data) {
		return err
	}
	relative, err := filepath.Rel(scan.root, path)
	scan.matching = append(scan.matching, filepath.ToSlash(relative))
	return err
}

func productionFilesMatching(t *testing.T, pattern *regexp.Regexp) []string {
	t.Helper()
	scan := &productionScan{root: moduleRoot(t), pattern: pattern}
	for _, top := range []string{"cmd", "internal", "pkg"} {
		if err := filepath.WalkDir(filepath.Join(scan.root, top), scan.visit); err != nil {
			t.Fatal(err)
		}
	}
	return scan.matching
}
