package initrepo

import (
	"io/fs"
	"path"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
)

// otherNames is each name, besides its own, that a manifest gives a package of the repository, with the directory of
// that package. A "#" import with a "*" is kept by what is before the "*".
func (r declarations) otherNames(packages map[string]manifest) map[string]string {
	dirOf := map[string]string{}
	for dir, found := range packages {
		dirOf[found.Name] = dir
	}
	names := map[string]string{}
	for at, table := range r.manifests {
		for name, spec := range table.dependencies() {
			if dir, ok := dependedOn(at, spec, dirOf, packages); ok && packages[dir].Name != name {
				names[name] = dir
			}
		}
		for key, value := range table.Imports {
			for _, target := range targetsOf(value) {
				if dir, ok := packageNamed(target, dirOf); ok {
					names[strings.TrimSuffix(strings.Split(key, "*")[0], "/")] = dir
				}
			}
		}
	}
	return names
}

// dependedOn is the repository package that a dependency specification of the manifest in at leads to.
func dependedOn(at, spec string, dirOf map[string]string, packages map[string]manifest) (string, bool) {
	protocol, rest, found := strings.Cut(spec, ":")
	if !found {
		return "", false
	}
	switch protocol {
	case "workspace", "npm":
		if version := strings.LastIndex(rest, "@"); version > 0 {
			rest = rest[:version]
		}
		if dir, ok := dirOf[rest]; ok {
			return dir, true
		}
	case "file", "link", "portal":
	default:
		return "", false
	}
	dir := path.Join(at, rest)
	_, ok := packages[dir]
	return dir, ok
}

func packageNamed(specifier string, dirOf map[string]string) (string, bool) {
	for name, dir := range dirOf {
		if specifier == name || strings.HasPrefix(specifier, name+"/") {
			return dir, true
		}
	}
	return "", false
}

// builtThroughPaths is the packages that some tsconfig paths entry names by a target that is not committed source.
func (r declarations) builtThroughPaths(snapshot fs.FS, packages map[string]manifest) map[string]bool {
	built := map[string]bool{}
	for file, content := range r.tsconfigs {
		baseURL, aliases := sourcescope.PathAliases(content)
		for _, targets := range aliases {
			for _, target := range targets {
				noteBuilt(snapshot, path.Join(path.Dir(file), baseURL, target), packages, built)
			}
		}
	}
	return built
}

// noteBuilt marks the packages that a paths target lies in without naming committed source there. A target that is
// a package's own directory leads where its package.json does, which is checked with the package's entry points.
func noteBuilt(snapshot fs.FS, target string, packages map[string]manifest, built map[string]bool) {
	before, after, wildcard := strings.Cut(target, "*")
	for dir := range packages {
		inside := target
		if wildcard && strings.HasPrefix(dir+"/", before) {
			// The "*" covers at least the package's own directory, so it is read as ending there.
			inside = dir + after
		}
		if strings.HasPrefix(inside, dir+"/") && !isSource(snapshot, inside) {
			built[dir] = true
		}
	}
}
