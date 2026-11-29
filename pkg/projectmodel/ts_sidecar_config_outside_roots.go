package projectmodel

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// diagTSNoProjectConfig is the code the TypeScript sidecar gives a scan that opened no project because it was sent no tsconfig.json.
const diagTSNoProjectConfig = "ts_no_project_config"

// nameTSConfigOutsideRoots makes the sidecar's "no tsconfig.json" cause true when the policy's roots held none but a directory
// above a root does: the sidecar sees only the files under the roots, so it cannot tell a repository with no tsconfig from one
// whose tsconfig lies outside them. The code, the coverage verdict and the files analysed do not change; only the message does.
func nameTSConfigOutsideRoots(model Model, snapshot fs.FS, roots []string) Model {
	if len(roots) == 0 {
		return model
	}
	scopes := selectedRootsFrom(roots)
	outside := tsConfigsAboveRoots(snapshot, scopes)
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

// tsConfigsAboveRoots is the tsconfig.json files in the directories above each root, up to the repository root, in path order.
func tsConfigsAboveRoots(snapshot fs.FS, roots []string) []string {
	var found []string
	for _, root := range roots {
		for _, dir := range directoriesAbove(root) {
			found = append(found, tsConfigIn(snapshot, dir)...)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// tsConfigIn is the path of the tsconfig.json in dir, as a list of one, or none when dir holds no regular file of that name.
func tsConfigIn(snapshot fs.FS, dir string) []string {
	candidate := path.Join(dir, "tsconfig.json")
	if info, err := fs.Stat(snapshot, candidate); err == nil && info.Mode().IsRegular() {
		return []string{candidate}
	}
	return nil
}

// directoriesAbove is the directories that contain dir, nearest first, ending at the repository root ".".
func directoriesAbove(dir string) []string {
	var above []string
	for dir != "." && dir != "/" {
		dir = path.Dir(dir)
		above = append(above, dir)
	}
	return above
}

func tsConfigOutsideRootsMessage(roots, outside []string) string {
	where := fmt.Sprintf("no tsconfig.json was discovered under the policy's roots (%s)", strings.Join(roots, ", "))
	if len(outside) == 1 {
		return fmt.Sprintf("%s, but a tsconfig.json exists outside them (%s): add its directory to the roots, or put a tsconfig.json under a root", where, outside[0])
	}
	return fmt.Sprintf("%s, but tsconfig.json files exist outside them (%s): add their directories to the roots, or put a tsconfig.json under a root", where, strings.Join(outside, ", "))
}
