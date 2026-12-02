package sourcescope

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// directoryTSConfigTarget is the config TypeScript reads for an extends of "." or "..", which it resolves as a directory:
// the file the directory's package.json names in its tsconfig field, read as an extends path, and the directory's
// tsconfig.json when the field is absent, is not a string, or names no file. It applies the rules the project analysis
// applies (#1155) to the same names, so the two readers select the same files (#1159): a target outside the snapshot or
// under node_modules is never looked up, and a file that is not a regular file is not one.
func directoryTSConfigTarget(snapshotRoot, directory string) string {
	if relative, found := packageFieldTarget(snapshotRoot, directory); found {
		return filepath.Join(snapshotRoot, filepath.FromSlash(relative))
	}
	return filepath.Join(directory, "tsconfig.json")
}

// packageFieldTarget is the snapshot-relative path of the config the directory's package.json field names. A directory
// above the snapshot root is never read, and whether a path outside the snapshot exists is never asked.
func packageFieldTarget(snapshotRoot, directory string) (string, bool) {
	resolvedRoot, err := filepath.EvalSymlinks(snapshotRoot)
	if err != nil {
		return "", false
	}
	resolvedDirectory, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(resolvedRoot, resolvedDirectory)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	relativeDirectory := filepath.ToSlash(rel)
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

// isRegularPath is whether the snapshot-relative path under root names a regular file by way of directories only. The
// project analysis reads the git tree, where a symlink is only its link text, so a link at any element of the path, not
// just the last, holds nothing it can read.
func isRegularPath(root, relative string) bool {
	current := root
	elements := strings.Split(relative, "/")
	for index, element := range elements {
		current = filepath.Join(current, element)
		info, err := os.Lstat(current)
		if err != nil {
			return false
		}
		wanted := info.IsDir()
		if index == len(elements)-1 {
			wanted = info.Mode().IsRegular()
		}
		if !wanted {
			return false
		}
	}
	return true
}

// packageFieldCandidates are the files tsc 7.0.2 reads for a package.json tsconfig field, as snapshot-relative paths in
// order (the same rules as pkg/projectmodel's, which both were checked against tsc --showConfig): a name ending in ".json"
// is that file and then that name with ".json" added, any other name is that name with ".json" added, and otherwise, or
// after it, the directory's tsconfig.json; a name that ends in a slash, or that is the snapshot root, is only the
// directory. An extensionless file and an upper-case ".JSON" are not read.
func packageFieldCandidates(written, target string) []string {
	asDirectory := path.Join(target, "tsconfig.json")
	switch {
	case strings.HasSuffix(written, "/"), target == ".":
		return []string{asDirectory}
	case strings.HasSuffix(target, ".json"):
		return []string{target, target + ".json", asDirectory}
	}
	return []string{target + ".json", asDirectory}
}

// packageJSONTSConfigField is the string in a package.json's tsconfig field, or "" when the file is not one the scan may
// read (see readManifestWithinSnapshot), or the file, the field or a string there is missing.
func packageJSONTSConfigField(snapshotRoot, manifestPath string) string {
	data, ok := readManifestWithinSnapshot(snapshotRoot, manifestPath)
	if !ok {
		return ""
	}
	var manifest struct {
		TSConfig any `json:"tsconfig"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return ""
	}
	field, _ := manifest.TSConfig.(string)
	return field
}
