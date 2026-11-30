package projectmodel

import "strings"

// A source file that no tsconfig lists is skipped by the analysis. It makes the model incomplete only if it is a
// first-party source: a file the classifier calls test_only, and a file under a directory the toolchain does not read,
// are neither counted in the unlisted diagnostics nor allowed to flip `complete` (#1065).

// firstPartyUnlisted returns scopes with each root's unlisted paths narrowed to the first-party ones. It copies a
// scope it changes, because the caller's slice is the sidecar response's.
func firstPartyUnlisted(scopes []RootScope, testOnly func(path string) bool) []RootScope {
	narrowed := make([]RootScope, len(scopes))
	for i, scope := range scopes {
		narrowed[i] = scope
		narrowed[i].UnlistedPaths = narrowedTo(scope.UnlistedPaths, func(p string) bool {
			return !isTestOnlyPath(testOnly, p) && !underUnreadDirectory(scope.Root, p)
		})
	}
	return narrowed
}

func isTestOnlyPath(testOnly func(path string) bool, p string) bool {
	return testOnly != nil && testOnly(p)
}

func narrowedTo(paths []string, keep func(path string) bool) []string {
	var kept []string
	for _, p := range paths {
		if keep(p) {
			kept = append(kept, p)
		}
	}
	return kept
}

// underUnreadDirectory is whether p sits under a vendor, testdata or underscore-prefixed directory below root. The
// directories of root itself and above it are not read, so a root named `_lib` does not excuse everything in it.
func underUnreadDirectory(root, p string) bool {
	relative := p
	if root != "." && root != "" {
		relative = strings.TrimPrefix(p, strings.TrimSuffix(root, "/")+"/")
	}
	directory, _, found := strings.Cut(relative, "/")
	for found {
		if isUnreadDirectoryName(directory) {
			return true
		}
		relative = strings.TrimPrefix(relative, directory+"/")
		directory, _, found = strings.Cut(relative, "/")
	}
	return false
}

func isUnreadDirectoryName(name string) bool {
	return name == "node_modules" || name == "vendor" || name == "testdata" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")
}
