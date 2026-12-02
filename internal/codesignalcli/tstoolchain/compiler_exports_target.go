package tstoolchain

import (
	"encoding/json"
	"path/filepath"
	"slices"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

// loadedExportSubpaths are the subpaths of the compiler's package.json "exports" that the analyzer loads.
var loadedExportSubpaths = []string{"./unstable/sync", "./unstable/ast", "./unstable/fs"}

// exportsLeavePackage is whether the compiler package's package.json names, for a subpath the analyzer loads, a target that is
// not a file under the package: one the way Node reads a target as invalid, or one whose real path, after every link, is
// outside the package's real directory. The analyzer applies the same rule when it loads, so this is where it is said before
// anything is started. A package.json that cannot be read or parsed names nothing, and is judged where it is read.
func exportsLeavePackage(compilerDir string) bool {
	exports, readable := readExports(compilerDir)
	realDir, err := filepath.EvalSymlinks(compilerDir)
	if !readable || err != nil {
		return false
	}
	return slices.ContainsFunc(loadedExportSubpaths, func(subpath string) bool {
		return slices.ContainsFunc(exportTargets(exports[subpath]), func(target string) bool {
			return targetOutsidePackage(realDir, target)
		})
	})
}

func readExports(compilerDir string) (map[string]json.RawMessage, bool) {
	data, err := boundedfs.ReadFile(compilerDir, "package.json", boundedfs.MaxConfigBytes)
	if err != nil {
		return nil, false
	}
	var manifest struct {
		Exports map[string]json.RawMessage `json:"exports"`
	}
	return manifest.Exports, json.Unmarshal(data, &manifest) == nil
}

func targetOutsidePackage(realDir, target string) bool {
	return !isPackageTarget(target) || !withinRealPath(realDir, filepath.Join(realDir, filepath.FromSlash(target)))
}
