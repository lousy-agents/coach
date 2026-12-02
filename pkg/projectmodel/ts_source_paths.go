package projectmodel

import (
	"path"
	"strings"
)

// isTypeScriptSource is a .ts, .tsx, .mts or .cts file. .mts and .cts are the module-specific forms of .ts, and a
// project lists and analyses them as it does a .ts file.
func isTypeScriptSource(p string) bool {
	switch path.Ext(p) {
	case ".ts", ".tsx", ".mts", ".cts":
		return true
	default:
		return false
	}
}

func withinRoot(root, p string) bool {
	return root == "." || root == "" || p == root || strings.HasPrefix(p, strings.TrimSuffix(root, "/")+"/")
}

// A source under a directory the language's own toolchain skips is not a first-party source: leaving it out is not a
// gap (#1065, AC6 as amended). The two languages keep their own lists. tsc skips node_modules and dot-prefixed
// directories by default, so those are all TypeScript hides: a TypeScript file under vendor, testdata or an
// underscore-prefixed directory is first-party and counts. The Go tool also ignores vendor, testdata and
// underscore-prefixed directories.

func isTypeScriptSkippedDirectory(name string) bool {
	return name == "node_modules" || strings.HasPrefix(name, ".")
}

// TypeScriptSkippedDirectory is whether a directory below a root holds no source the TypeScript analysis reads: node_modules,
// or a name that starts with a dot. A root's own name is not judged.
func TypeScriptSkippedDirectory(name string) bool {
	return isTypeScriptSkippedDirectory(name)
}

func isGoIgnoredDirectory(name string) bool {
	return isTypeScriptSkippedDirectory(name) || name == "vendor" || name == "testdata" || strings.HasPrefix(name, "_")
}

// TypeScriptFirstPartySource is whether path is a TypeScript source the scan counts as first-party under root: a .ts,
// .tsx, .mts or .cts file under root that is not a declaration file and sits under no node_modules or dot-prefixed directory. The
// coverage preview asks it, so it lists the sources the scan analyses and no others.
func TypeScriptFirstPartySource(root, path string) bool {
	return isTypeScriptSource(path) && withinRoot(root, path) && !isDeclarationFile(path) && !underDirectoryNamed(root, path, isTypeScriptSkippedDirectory)
}

// isDeclarationFile is a TypeScript declaration file, which declares types and holds nothing for a rule to read, so
// it never counts as unanalysed source.
func isDeclarationFile(p string) bool {
	return strings.HasSuffix(p, ".d.ts") || strings.HasSuffix(p, ".d.mts") || strings.HasSuffix(p, ".d.cts")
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
