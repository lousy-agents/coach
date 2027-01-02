package initrepo

import (
	"encoding/json"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// standardConditions are the export conditions that resolution takes with no setting of the project's.
var standardConditions = []string{"types", "import", "require", "node", "default"}

// leadsToSource is whether every entry point the manifest names is committed TypeScript, or is one that reached says
// an import has been led through. It is strict, because which condition a resolver takes depends on settings that
// are not read here. A pattern with "*" is never vouched for, since one import shows nothing of the others.
func (m manifest) leadsToSource(snapshot fs.FS, dir string, reached func(subpath string) bool) bool {
	if len(m.Exports) > 0 {
		var exports any
		return json.Unmarshal(m.Exports, &exports) == nil && allSource(snapshot, dir, subpathsOf(exports), reached)
	}
	entry := m.Main
	if entry == "" {
		// With no entry field and no index, the package cannot be imported by its bare name at all.
		if !hasIndex(snapshot, dir) {
			return true
		}
		entry = "index"
	}
	return allSource(snapshot, dir, map[string]any{".": entry}, reached)
}

func hasIndex(snapshot fs.FS, dir string) bool {
	return slices.ContainsFunc([]string{"index.ts", "index.tsx", "index.js", "index.jsx", "index.mjs", "index.cjs"}, func(name string) bool {
		_, err := fs.Stat(snapshot, path.Join(dir, name))
		return err == nil
	})
}

func allSource(snapshot fs.FS, dir string, entries map[string]any, reached func(subpath string) bool) bool {
	for subpath, entry := range entries {
		if !strings.Contains(subpath, "*") && reached(subpath) {
			continue
		}
		targets := targetsOf(entry)
		if len(targets) == 0 || slices.ContainsFunc(targets, func(target string) bool { return !isSource(snapshot, path.Join(dir, target)) }) {
			return false
		}
	}
	return true
}

// isSource is whether target names committed TypeScript, as resolution would find it. A target with "*" is one where
// the directory before the "*" is committed.
func isSource(snapshot fs.FS, target string) bool {
	if before, _, wildcard := strings.Cut(target, "*"); wildcard {
		_, err := fs.Stat(snapshot, path.Dir(before+"x"))
		return err == nil
	}
	return slices.ContainsFunc(sourceCandidates(target), func(candidate string) bool {
		info, err := fs.Stat(snapshot, candidate)
		return err == nil && !info.IsDir()
	})
}

func sourceCandidates(target string) []string {
	ext := path.Ext(target)
	stem := strings.TrimSuffix(target, ext)
	switch ext {
	case ".ts", ".tsx", ".mts", ".cts":
		return []string{target}
	case ".js", ".jsx":
		return []string{stem + ".ts", stem + ".tsx"}
	case ".mjs":
		return []string{stem + ".mts"}
	case ".cjs":
		return []string{stem + ".cts"}
	default:
		return []string{target + ".ts", target + ".tsx", target + "/index.ts", target + "/index.tsx"}
	}
}
