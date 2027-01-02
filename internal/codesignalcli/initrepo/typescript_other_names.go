package initrepo

import (
	"maps"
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
		maps.Copy(names, aliasedDependencies(at, table.dependencies(), dirOf, packages))
		maps.Copy(names, importsNames(table.Imports, dirOf))
	}
	return names
}

func aliasedDependencies(at string, dependencies, dirOf map[string]string, packages map[string]manifest) map[string]string {
	names := maps.Clone(dependencies)
	maps.DeleteFunc(names, func(name, spec string) bool {
		dir, ok := dependedOn(at, spec, dirOf, packages)
		return !ok || packages[dir].Name == name
	})
	for name, spec := range names {
		names[name], _ = dependedOn(at, spec, dirOf, packages)
	}
	return names
}

// importsNames is the names that a package.json "imports" table gives a package.
func importsNames(imports map[string]any, dirOf map[string]string) map[string]string {
	names := map[string]string{}
	for key, value := range imports {
		name, _, _ := strings.Cut(key, "*")
		if dir, ok := firstPackageNamed(targetsOf(value), dirOf); ok {
			names[strings.TrimSuffix(name, "/")] = dir
		}
	}
	return names
}

func firstPackageNamed(specifiers []string, dirOf map[string]string) (string, bool) {
	for _, specifier := range specifiers {
		if dir, ok := packageNamed(specifier, dirOf); ok {
			return dir, true
		}
	}
	return "", false
}
