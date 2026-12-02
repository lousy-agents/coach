package sourcescope

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// packageFieldTarget is the snapshot-relative path of the config the directory's package.json field names. A directory
// above the snapshot root is never read, and whether a path outside the snapshot exists is never asked.
func packageFieldTarget(snapshotRoot, directory string) (string, bool) {
	resolvedRoot, relativeDirectory, ok := snapshotRelativeDirectory(snapshotRoot, directory)
	if !ok {
		return "", false
	}
	field := packageJSONTSConfigField(snapshotRoot, filepath.Join(directory, "package.json"))
	if field == "" || path.IsAbs(field) || filepath.IsAbs(field) {
		return "", false
	}
	written := strings.ReplaceAll(field, `\`, "/")
	target := path.Join(relativeDirectory, written)
	if target == ".." || strings.HasPrefix(target, "../") || slices.Contains(strings.Split(target, "/"), "node_modules") {
		return "", false
	}
	for _, candidate := range packageFieldCandidates(written, target) {
		if isRegularPath(resolvedRoot, candidate) {
			return candidate, true
		}
	}
	return "", false
}

// snapshotRelativeDirectory is the resolved snapshot root and the slash-separated path of directory under it. A directory
// above the root has no such path: it is never read.
func snapshotRelativeDirectory(snapshotRoot, directory string) (resolvedRoot, relative string, ok bool) {
	resolvedRoot, err := filepath.EvalSymlinks(snapshotRoot)
	if err != nil {
		return "", "", false
	}
	resolvedDirectory, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", "", false
	}
	rel, err := filepath.Rel(resolvedRoot, resolvedDirectory)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", false
	}
	return resolvedRoot, filepath.ToSlash(rel), true
}
