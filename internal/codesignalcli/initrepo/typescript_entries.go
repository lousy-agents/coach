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

// leadsToSource is whether every entry point the manifest names is committed TypeScript. It is strict, because
// which condition a resolver takes depends on settings that are not read here.
func (m manifest) leadsToSource(snapshot fs.FS, dir string) bool {
	entries := []any{m.Main}
	if m.Main == "" {
		// With no entry field and no index, the package cannot be imported by its bare name at all.
		if !hasIndex(snapshot, dir) {
			return len(m.Exports) == 0 || m.exportsLeadToSource(snapshot, dir)
		}
		entries = []any{"index"}
	}
	if len(m.Exports) > 0 {
		return m.exportsLeadToSource(snapshot, dir)
	}
	return allSource(snapshot, dir, entries)
}

func (m manifest) exportsLeadToSource(snapshot fs.FS, dir string) bool {
	var exports any
	return json.Unmarshal(m.Exports, &exports) == nil && allSource(snapshot, dir, subpathsOf(exports))
}

func hasIndex(snapshot fs.FS, dir string) bool {
	return slices.ContainsFunc([]string{"index.ts", "index.tsx", "index.js", "index.jsx", "index.mjs", "index.cjs"}, func(name string) bool {
		_, err := fs.Stat(snapshot, path.Join(dir, name))
		return err == nil
	})
}

func allSource(snapshot fs.FS, dir string, entries []any) bool {
	for _, entry := range entries {
		targets := targetsOf(entry)
		if len(targets) == 0 || slices.ContainsFunc(targets, func(target string) bool { return !isSource(snapshot, path.Join(dir, target)) }) {
			return false
		}
	}
	return true
}

// subpathsOf is one value for each subpath that exports names, leaving out files that are not code.
func subpathsOf(exports any) []any {
	object, _ := exports.(map[string]any)
	var subpaths []any
	for key, value := range object {
		if !strings.HasPrefix(key, ".") {
			return []any{exports}
		}
		if ext := path.Ext(key); ext != ".json" && ext != ".css" && value != nil {
			subpaths = append(subpaths, value)
		}
	}
	if object == nil {
		return []any{exports}
	}
	return subpaths
}

// targetsOf is the files that the standard conditions of one export value can select.
func targetsOf(value any) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case map[string]any:
		var targets []string
		for _, condition := range standardConditions {
			targets = append(targets, targetsOf(typed[condition])...)
		}
		return targets
	default:
		return nil
	}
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
