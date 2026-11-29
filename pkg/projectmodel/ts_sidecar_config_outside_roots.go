package projectmodel

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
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
	if len(scopes) == 0 {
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

func tsConfigOutsideRootsMessage(roots, outside []string) string {
	where := fmt.Sprintf("no tsconfig.json was discovered under the policy's roots (%s)", strings.Join(roots, ", "))
	directories := make([]string, len(outside))
	for i, config := range outside {
		directories[i] = path.Dir(config)
	}
	remedy := "or put a tsconfig.json under a root"
	if len(outside) == 1 {
		return fmt.Sprintf("%s, but a tsconfig.json exists outside them (%s): add its directory (%s) to the roots, %s", where, outside[0], listed(directories, true), remedy)
	}
	return fmt.Sprintf("%s, but tsconfig.json files exist outside them (%s): add their directories (%s) to the roots, %s", where, listed(outside, false), listed(directories, true), remedy)
}

// listed is the first few items, quoted or not, and how many more there are.
func listed(items []string, quoted bool) string {
	shown := items[:min(len(items), namedTSConfigLimit)]
	names := make([]string, len(shown))
	for i, item := range shown {
		names[i] = item
		if quoted {
			names[i] = strconv.Quote(item)
		}
	}
	text := strings.Join(names, ", ")
	if more := len(items) - len(shown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}
