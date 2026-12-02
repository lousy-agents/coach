package codesignalcli

import (
	"errors"
	"io/fs"
	"path"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var errTSConfigFound = errors.New("tsconfig.json found")

// typeScriptInRoots names the TypeScript under roots that the TypeScript analysis would read: the first tsconfig.json, or
// else the first first-party TypeScript source, and the empty string where there is neither. It reads source by the
// analysis's own rule (projectmodel.TypeScriptFirstPartySource), so declaration files and files under node_modules or a
// dot-prefixed directory below a root are never named.
func typeScriptInRoots(snapshot fs.FS, roots []string) string {
	finder := &typeScriptFinder{}
	for _, root := range roots {
		finder.root = path.Clean(root)
		if errors.Is(fs.WalkDir(snapshot, finder.root, finder.visit), errTSConfigFound) {
			return "the roots hold a TypeScript project (" + finder.config + ")"
		}
	}
	if finder.source != "" {
		return "the roots hold TypeScript source (" + finder.source + ")"
	}
	return ""
}

type typeScriptFinder struct {
	root, config, source string
}

func (f *typeScriptFinder) visit(name string, entry fs.DirEntry, err error) error {
	switch {
	case err != nil:
		return nil
	case entry.IsDir():
		return f.skipDirectory(name)
	case path.Base(name) == "tsconfig.json":
		f.config = name
		return errTSConfigFound
	case f.source == "" && projectmodel.TypeScriptFirstPartySource(f.root, name):
		f.source = name
	}
	return nil
}

// skipDirectory skips a directory below the root that the TypeScript analysis does not read. The root's own name is not
// judged, so a root named .tools is read.
func (f *typeScriptFinder) skipDirectory(name string) error {
	if name != f.root && projectmodel.TypeScriptSkippedDirectory(path.Base(name)) {
		return fs.SkipDir
	}
	return nil
}
