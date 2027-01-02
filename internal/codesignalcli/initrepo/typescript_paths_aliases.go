package initrepo

import (
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
)

// builtThroughPaths is the packages that some tsconfig paths entry names by a target that is not committed source.
func (r declarations) builtThroughPaths(snapshot fs.FS, packages map[string]manifest) map[string]bool {
	built := map[string]bool{}
	for _, target := range r.pathTargets() {
		for _, dir := range builtBy(snapshot, target, packages) {
			built[dir] = true
		}
	}
	return built
}

// pathTargets is every paths target of every tsconfig file, from the root of the repository.
func (r declarations) pathTargets() []string {
	var joined []string
	for file, content := range r.tsconfigs {
		baseURL, aliases := sourcescope.PathAliases(content)
		base := path.Join(path.Dir(file), baseURL)
		for _, target := range slices.Concat(slices.Collect(maps.Values(aliases))...) {
			joined = append(joined, path.Join(base, target))
		}
	}
	return joined
}

// builtBy is the packages that a paths target lies in without naming committed source there. A target that is a
// package's own directory leads where its package.json does, which is checked with the package's entry points.
func builtBy(snapshot fs.FS, target string, packages map[string]manifest) []string {
	before, after, wildcard := strings.Cut(target, "*")
	var built []string
	for dir := range packages {
		inside := target
		if wildcard && strings.HasPrefix(dir+"/", before) {
			// The "*" covers at least the package's own directory, so it is read as ending there.
			inside = dir + after
		}
		if strings.HasPrefix(inside, dir+"/") && !isSource(snapshot, inside) {
			built = append(built, dir)
		}
	}
	return built
}
