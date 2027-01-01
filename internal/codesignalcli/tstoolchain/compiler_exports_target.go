package tstoolchain

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

// loadedExportSubpaths are the subpaths of the compiler's package.json "exports" that the analyzer loads. 7.0 publishes its
// API under "./unstable/"; a compiler with no such export is read as 7.1, as the analyzer reads it.
func loadedExportSubpaths(exports map[string]json.RawMessage) []string {
	for subpath := range exports {
		if strings.HasPrefix(subpath, "./unstable/") {
			return []string{"./unstable/sync", "./unstable/ast", "./unstable/fs"}
		}
	}
	return []string{"./sync", "./ast", "./fs"}
}

// manifestLeavesPackage is whether the compiler package's package.json names, for what the analyzer loads, a target that is not a
// file under the package: for an export subpath it loads, or for any import, a target Node reads as invalid or that names
// another package, or one whose real path, after every link, is outside the package's real directory. A field spelled in
// another case ("Exports", "IMPORTS") is refused too, because JSON readers disagree about which of the spellings is the field.
// The analyzer applies the same rules when it loads, so this is where it is said before anything is started. A package.json that
// cannot be read or parsed names nothing, and is judged where it is read.
func manifestLeavesPackage(compilerDir string) bool {
	fields, readable := readManifestFields(compilerDir)
	realDir, err := filepath.EvalSymlinks(compilerDir)
	if !readable || err != nil {
		return false
	}
	return hasFieldSpelledInAnotherCase(fields) || exportsLeavePackage(realDir, fields["exports"]) || importsLeavePackage(realDir, fields["imports"])
}

func exportsLeavePackage(realDir string, raw json.RawMessage) bool {
	var exports map[string]json.RawMessage
	if json.Unmarshal(raw, &exports) != nil {
		return false
	}
	return slices.ContainsFunc(loadedExportSubpaths(exports), func(subpath string) bool {
		return slices.ContainsFunc(exportTargets(exports[subpath]), func(target string) bool {
			return targetOutsidePackage(realDir, target)
		})
	})
}

func readManifestFields(compilerDir string) (map[string]json.RawMessage, bool) {
	data, err := boundedfs.ReadFile(compilerDir, "package.json", boundedfs.MaxConfigBytes)
	if err != nil {
		return nil, false
	}
	var fields map[string]json.RawMessage
	return fields, json.Unmarshal(data, &fields) == nil
}

// hasFieldSpelledInAnotherCase is whether a key is "exports" or "imports" in any case but the one Node reads.
func hasFieldSpelledInAnotherCase(fields map[string]json.RawMessage) bool {
	for key := range fields {
		if isOtherCaseOfField(key) {
			return true
		}
	}
	return false
}

func isOtherCaseOfField(key string) bool {
	return slices.ContainsFunc([]string{"exports", "imports"}, func(field string) bool {
		return key != field && strings.EqualFold(key, field)
	})
}

func targetOutsidePackage(realDir, target string) bool {
	return !isPackageTarget(target) || !withinRealPath(realDir, filepath.Join(realDir, filepath.FromSlash(urlIgnoredCharacters.Replace(target))))
}
