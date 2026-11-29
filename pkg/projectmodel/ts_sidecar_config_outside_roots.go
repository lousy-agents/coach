package projectmodel

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

// diagTSNoProjectConfig is the code the TypeScript sidecar gives a scan that opened no project because it was sent no tsconfig.json.
const diagTSNoProjectConfig = "ts_no_project_config"

const (
	tsConfigName       = "tsconfig.json"
	namedTSConfigLimit = 5
)

// nameTSConfigOutsideRoots makes the sidecar's "no tsconfig.json" cause true when the policy's roots held none but the
// repository has one outside them: the sidecar sees only the files under the roots, so it cannot tell a repository with no
// tsconfig from one whose tsconfig lies outside them. The code, the coverage verdict and the files analysed do not change;
// only the message does.
func nameTSConfigOutsideRoots(model Model, snapshot fs.FS, roots []string) Model {
	scopes := selectedRootsFrom(roots)
	if len(scopes) == 0 || !hasNoConfigCause(model) {
		return model
	}
	outside := tsConfigsOutsideRoots(snapshot, scopes)
	if len(outside) == 0 {
		return model
	}
	diagnostics := slices.Clone(model.Coverage.Diagnostics)
	for i, diagnostic := range diagnostics {
		if diagnostic.Code == diagTSNoProjectConfig {
			diagnostics[i].Message = tsConfigOutsideRootsMessage(scopes, outside)
		}
	}
	model.Coverage.Diagnostics = diagnostics
	model.Coverage = canonicalCoverage(model.Coverage)
	return model
}

// hasNoConfigCause reports whether the sidecar's answer holds the cause this file words; the repository is searched only then.
func hasNoConfigCause(model Model) bool {
	return slices.ContainsFunc(model.Coverage.Diagnostics, func(diagnostic Diagnostic) bool {
		return diagnostic.Code == diagTSNoProjectConfig
	})
}

// tsConfigsOutsideRoots is the tsconfig.json regular files of the repository that no root contains, in path order. A
// dependency directory and the git directory are not the repository's own.
func tsConfigsOutsideRoots(snapshot fs.FS, roots []string) []string {
	var found []string
	_ = fs.WalkDir(snapshot, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case entry.IsDir():
			if base := path.Base(name); base == "node_modules" || base == ".git" || underAnyRoot(name, roots) {
				return fs.SkipDir
			}
		case path.Base(name) == tsConfigName && entry.Type().IsRegular():
			found = append(found, name)
		}
		return nil
	})
	slices.Sort(found)
	return found
}

// underAnyRoot reports whether name is a root or lies below one; src2 is not below src, and every path is below ".".
func underAnyRoot(name string, roots []string) bool {
	for _, root := range roots {
		if name == root || strings.HasPrefix(name, root+"/") {
			return true
		}
	}
	return false
}
