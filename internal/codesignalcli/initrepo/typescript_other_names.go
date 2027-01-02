package initrepo

import (
	"path"
	"strings"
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
		addAliasedDependencies(names, at, table.dependencies(), dirOf, packages)
		addImportsNames(names, table.Imports, dirOf)
	}
	return names
}

func addAliasedDependencies(names map[string]string, at string, dependencies, dirOf map[string]string, packages map[string]manifest) {
	for name, spec := range dependencies {
		if dir, ok := dependedOn(at, spec, dirOf, packages); ok && packages[dir].Name != name {
			names[name] = dir
		}
	}
}

// addImportsNames adds the names that a package.json "imports" table gives a package.
func addImportsNames(names map[string]string, imports map[string]any, dirOf map[string]string) {
	for key, value := range imports {
		name, _, _ := strings.Cut(key, "*")
		for _, target := range targetsOf(value) {
			if dir, ok := packageNamed(target, dirOf); ok {
				names[strings.TrimSuffix(name, "/")] = dir
			}
		}
	}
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
