package codesignalcli

import (
	"io/fs"
	"path"
	"strings"
)

// typeScriptInRoots names the TypeScript a Go analysis found under roots that hold no Go module: the first tsconfig.json,
// or else the first TypeScript source file, and the empty string where there is neither. A policy that names no language
// runs the Go analysis, so on a TypeScript tree this is what turns a Go-only cause into a next step. node_modules and
// dot-prefixed directories hold dependencies and tooling, not the project.
func typeScriptInRoots(snapshot fs.FS, roots []string) string {
	var config, source string
	for _, root := range roots {
		_ = fs.WalkDir(snapshot, path.Clean(root), func(name string, entry fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return nil
			case entry.IsDir():
				return skipNonProjectDirectory(name)
			case config == "" && path.Base(name) == "tsconfig.json":
				config = name
			case source == "" && isTypeScriptSourceName(name):
				source = name
			}
			return nil
		})
	}
	if config != "" {
		return "they hold a TypeScript project (" + config + ")"
	}
	if source != "" {
		return "they hold TypeScript source (" + source + ")"
	}
	return ""
}

func skipNonProjectDirectory(name string) error {
	base := path.Base(name)
	if base == "node_modules" || strings.HasPrefix(base, ".") && name != "." && base != "." {
		return fs.SkipDir
	}
	return nil
}

func isTypeScriptSourceName(name string) bool {
	if strings.HasSuffix(name, ".d.ts") {
		return false
	}
	switch path.Ext(name) {
	case ".ts", ".tsx", ".mts", ".cts":
		return true
	}
	return false
}
