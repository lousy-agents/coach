package projectmodel

import "strings"

func isTypeScriptSource(p string) bool {
	return strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".tsx")
}

func withinRoot(root, p string) bool {
	return root == "." || root == "" || p == root || strings.HasPrefix(p, strings.TrimSuffix(root, "/")+"/")
}

// A source under a directory the language's toolchain does not build from is not a first-party source: skipping it is
// not a gap (#1065, AC6). node_modules, vendor, testdata and dot-prefixed directories are never built; directories whose
// names start with an underscore are ignored by the Go tool and are likewise hidden from coverage. A test-pattern
// directory such as __tests__ starts with an underscore too, but the test classifier decides before this rule, so it is
// never hidden by the underscore.

func isNeverBuiltDirectory(name string) bool {
	return name == "node_modules" || name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".")
}

func isHiddenDirectory(name string) bool {
	return isNeverBuiltDirectory(name) || strings.HasPrefix(name, "_")
}

// underDirectoryNamed is whether p sits under a directory below root whose name satisfies hides. The directories of
// root itself and above it are not judged, so a root named `_lib` does not hide everything in it.
func underDirectoryNamed(root, p string, hides func(name string) bool) bool {
	relative := p
	if root != "." && root != "" {
		relative = strings.TrimPrefix(p, strings.TrimSuffix(root, "/")+"/")
	}
	directory, rest, found := strings.Cut(relative, "/")
	for found {
		if hides(directory) {
			return true
		}
		directory, rest, found = strings.Cut(rest, "/")
	}
	return false
}
