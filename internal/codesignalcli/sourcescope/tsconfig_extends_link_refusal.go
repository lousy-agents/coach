package sourcescope

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// extendsRefusedByLink is whether extends, written from the config in dir, names a base the project analysis refuses
// because a symbolic link stands on its way, as pkg/projectmodel does: an explicit path none of whose candidates is a
// regular file and one of which runs into a link, or "." or ".." whose package.json, tsconfig field target or tsconfig.json
// is a link or sits behind one. A config with such a base is not read by the analysis, so source scope does not label
// production what only it would select (#1193). A path above the snapshot is never looked at: the analysis reads only the
// revision, so whether a host directory there is a link cannot change what it refuses.
func extendsRefusedByLink(snapshotRoot, dir, extends string) bool {
	resolvedRoot, relativeDir, ok := snapshotRelativeDirectory(snapshotRoot, dir)
	if !ok || !isTSConfigPathSpecifier(extends) || filepath.IsAbs(extends) {
		return false
	}
	written := path.Join(relativeDir, strings.ReplaceAll(extends, `\`, "/"))
	if written == ".." || strings.HasPrefix(written, "../") {
		return false
	}
	if extends == "." || extends == ".." {
		return directoryExtendsRefusedByLink(snapshotRoot, resolvedRoot, written)
	}
	candidates := []string{written}
	if !strings.HasSuffix(written, ".json") {
		candidates = append(candidates, written+".json")
	}
	if slices.ContainsFunc(candidates, func(candidate string) bool { return isRegularPath(resolvedRoot, candidate) }) {
		return false
	}
	return slices.ContainsFunc(candidates, func(candidate string) bool { return linkOnPath(resolvedRoot, candidate) })
}

func directoryExtendsRefusedByLink(snapshotRoot, resolvedRoot, directory string) bool {
	if linkOnPath(resolvedRoot, path.Join(directory, "package.json")) {
		return true
	}
	absolute := filepath.Join(resolvedRoot, filepath.FromSlash(directory))
	switch _, outcome := packageFieldTarget(snapshotRoot, absolute); outcome {
	case fieldStopsAtALink:
		return true
	case fieldNamesAConfig:
		return false
	}
	_, candidates := packageFieldCandidatePaths(snapshotRoot, absolute)
	if slices.ContainsFunc(candidates, func(candidate string) bool { return linkOnPath(resolvedRoot, candidate) }) {
		return true
	}
	return linkOnPath(resolvedRoot, path.Join(directory, "tsconfig.json"))
}

// linkOnPath is whether an element of the snapshot-relative path under root is a symbolic link.
func linkOnPath(root, relative string) bool {
	current := root
	for _, element := range strings.Split(relative, "/") {
		current = filepath.Join(current, element)
		info, err := os.Lstat(current)
		if err != nil {
			return false
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return true
		}
	}
	return false
}
