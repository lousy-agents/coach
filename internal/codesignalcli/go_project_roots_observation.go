package codesignalcli

import (
	"io/fs"
	"path"
	"strings"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// goEmptyRootsObservation is what the Go backend saw around roots that analysed no file, so project_roots_empty can say
// why none was analysed instead of only that none was.
type goEmptyRootsObservation struct {
	// modulesAbove is the go.mod files above the policy's roots, read only when the roots held no module.
	modulesAbove []string
	// sourceInSkippedDirectories is whether a Go file sits under testdata, vendor or a dot-prefixed directory of a root, which
	// the Go tool and so Coach never read.
	sourceInSkippedDirectories bool
	// sourceOutsideModules is whether a Go file lies under a root but in no module: a module's files are all that Coach reads,
	// and no file was seen, so a Go file elsewhere under the roots belongs to none.
	sourceOutsideModules bool
	// typeScript names the TypeScript under roots that hold no module (see typeScriptInRoots), and is empty otherwise.
	typeScript string
}

// observeEmptyGoRoots reads what project_roots_empty needs, and only when coverage is complete with no file seen: a scan
// that analysed a file, or stopped early for another cause, reads nothing.
func observeEmptyGoRoots(snapshot fs.FS, coverage projectmodel.Coverage, roots []string) goEmptyRootsObservation {
	if !coverage.Complete || coverage.Counts["files_seen"] != 0 {
		return goEmptyRootsObservation{}
	}
	observed := goEmptyRootsObservation{modulesAbove: goModulesAboveEmptyRoots(snapshot, coverage, roots)}
	if coverage.Counts["roots_seen"] == 0 {
		observed.typeScript = typeScriptInRoots(snapshot, roots)
	}
	for _, root := range roots {
		_ = fs.WalkDir(snapshot, path.Clean(root), observed.noteGoSource)
	}
	return observed
}

// noteGoSource records where a Go file lies. No file was seen, so one that is not under a directory the Go tool skips
// belongs to no module.
func (o *goEmptyRootsObservation) noteGoSource(name string, entry fs.DirEntry, err error) error {
	if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".go") {
		return nil
	}
	if underSkippedDirectory(name) {
		o.sourceInSkippedDirectories = true
		return nil
	}
	o.sourceOutsideModules = true
	return nil
}

// underSkippedDirectory is whether a directory above name is one the Go tool does not walk into. A root cannot itself sit
// under one: module discovery skips them, so such a root holds no module and never reaches this check.
func underSkippedDirectory(name string) bool {
	for _, directory := range strings.Split(path.Dir(name), "/") {
		if directory == "testdata" || directory == "vendor" || strings.HasPrefix(directory, ".") && directory != "." {
			return true
		}
	}
	return false
}
