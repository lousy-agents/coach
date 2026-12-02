package tstoolchain

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

// loadedExportSubpaths are the subpaths of the compiler's package.json "exports" that the analyzer loads.
var loadedExportSubpaths = []string{"./unstable/sync", "./unstable/ast", "./unstable/fs"}

// exportsLeavePackage is whether the compiler package's package.json names, for a subpath the analyzer loads, a target that is
// not a file under the package: one the way Node reads a target as invalid, or one whose real path, after every link, is
// outside the package's real directory. The analyzer applies the same rule when it loads, so this is where it is said before
// anything is started. A package.json that cannot be read or parsed names nothing, and is judged where it is read.
func exportsLeavePackage(compilerDir string) bool {
	data, err := boundedfs.ReadFile(compilerDir, "package.json", boundedfs.MaxConfigBytes)
	if err != nil {
		return false
	}
	var manifest struct {
		Exports map[string]json.RawMessage `json:"exports"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return false
	}
	realDir, err := filepath.EvalSymlinks(compilerDir)
	if err != nil {
		return false
	}
	for _, subpath := range loadedExportSubpaths {
		for _, target := range exportTargets(manifest.Exports[subpath]) {
			if !isPackageTarget(target) || !withinRealPath(realDir, filepath.Join(realDir, filepath.FromSlash(target))) {
				return true
			}
		}
	}
	return false
}

// exportTargets are the strings an exports entry names: the entry itself, or the node, import and default conditions of it,
// which are the ones the analyzer picks among.
func exportTargets(raw json.RawMessage) []string {
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return []string{single}
	}
	var conditions map[string]json.RawMessage
	if json.Unmarshal(raw, &conditions) != nil {
		return nil
	}
	var targets []string
	for _, condition := range []string{"node", "import", "default"} {
		var target string
		if json.Unmarshal(conditions[condition], &target) == nil && conditions[condition] != nil {
			targets = append(targets, target)
		}
	}
	return targets
}

// isPackageTarget is Node's rule for the target of an exports entry: it starts with "./", and no segment after that is empty,
// ".", ".." or "node_modules", so it can only name a file under the package. An encoded segment is not decoded, so it is refused.
func isPackageTarget(target string) bool {
	if !strings.HasPrefix(target, "./") || strings.Contains(target, "%") {
		return false
	}
	for _, segment := range strings.Split(strings.ReplaceAll(target[2:], `\`, "/"), "/") {
		if segment == "" || segment == "." || segment == ".." || strings.EqualFold(segment, "node_modules") {
			return false
		}
	}
	return true
}
