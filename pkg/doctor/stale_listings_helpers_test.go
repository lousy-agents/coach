package doctor_test

import (
	"maps"
	"slices"
)

// staleListings returns one line per name a package's section of policy lists that the package does not export.
func staleListings(root, policy string) []string {
	exported := map[string][]string{}
	for _, source := range goSources(root, false) {
		pkg := policyPackageName(packageDir(source))
		exported[pkg] = append(exported[pkg], exportedNamesIn(source.file)...)
	}
	var stale []string
	for _, pkg := range slices.Sorted(maps.Keys(exported)) {
		stale = append(stale, staleIn(pkg, policyListedNames(policy, pkg), exported[pkg])...)
	}
	return stale
}

func staleIn(pkg string, listed map[string]bool, exported []string) []string {
	var stale []string
	for _, name := range slices.Sorted(maps.Keys(listed)) {
		if !slices.Contains(exported, name) {
			stale = append(stale, pkg+" lists "+name+", which it does not export")
		}
	}
	return stale
}
