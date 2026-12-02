package sourcescope

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// fieldOutcome is what a directory's package.json tsconfig field comes to.
type fieldOutcome int

const (
	// fieldNamesNothing is a field that is absent, is not a string, or names no file: the directory's tsconfig.json is read.
	fieldNamesNothing fieldOutcome = iota
	fieldNamesAConfig
	// fieldStopsAtALink is a field whose target is a symlink. The project analysis reads the link as text and finds no
	// config there, so no config is read for the directory at all, and the directory's tsconfig.json is not a fallback.
	fieldStopsAtALink
)

// packageFieldTarget is the snapshot-relative path of the config the directory's package.json field names. A directory
// above the snapshot root is never read, and whether a path outside the snapshot exists is never asked.
func packageFieldTarget(snapshotRoot, directory string) (string, fieldOutcome) {
	resolvedRoot, candidates := packageFieldCandidatePaths(snapshotRoot, directory)
	for _, candidate := range candidates {
		switch classifyPath(resolvedRoot, candidate) {
		case pathRegular:
			return candidate, fieldNamesAConfig
		case pathEndsInLink:
			return "", fieldStopsAtALink
		}
	}
	return "", fieldNamesNothing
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

// packageFieldCandidatePaths is the resolved snapshot root and the snapshot-relative files the directory's package.json
// field may name, in the order tsc reads them; none for a field that is absent, not a string, absolute, above the
// snapshot or under node_modules.
func packageFieldCandidatePaths(snapshotRoot, directory string) (string, []string) {
	resolvedRoot, relativeDirectory, ok := snapshotRelativeDirectory(snapshotRoot, directory)
	if !ok {
		return "", nil
	}
	field := packageJSONTSConfigField(snapshotRoot, filepath.Join(directory, "package.json"))
	if field == "" || path.IsAbs(field) || filepath.IsAbs(field) {
		return resolvedRoot, nil
	}
	written := strings.ReplaceAll(field, `\`, "/")
	target := path.Join(relativeDirectory, written)
	if target == ".." || strings.HasPrefix(target, "../") || slices.Contains(strings.Split(target, "/"), "node_modules") {
		return resolvedRoot, nil
	}
	return resolvedRoot, packageFieldCandidates(written, target)
}
