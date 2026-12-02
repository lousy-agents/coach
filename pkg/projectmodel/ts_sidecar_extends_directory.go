package projectmodel

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
)

// resolveDirectoryExtends is the config tsc reads for an extends of "." or "..", which it resolves as a directory: the
// file the directory's package.json names in its tsconfig field, read as an extends path, and the directory's tsconfig.json
// when the field is absent, is not a string, or names no file (#1154).
func resolveDirectoryExtends(snapshot fs.FS, directory string) (string, bool) {
	if directory == ".." || strings.HasPrefix(directory, "../") || isWithinNodeModules(directory) {
		return "", false
	}
	if named, ok := resolvePackageTSConfigField(snapshot, directory); ok {
		return named, true
	}
	fallback := path.Join(directory, "tsconfig.json")
	return fallback, isRegularFile(snapshot, fallback)
}

func resolvePackageTSConfigField(snapshot fs.FS, directory string) (string, bool) {
	field := packageTSConfigField(snapshot, path.Join(directory, "package.json"))
	if field == "" || path.IsAbs(field) {
		return "", false
	}
	written := strings.ReplaceAll(field, "\\", "/")
	target := path.Join(directory, written)
	if target == ".." || strings.HasPrefix(target, "../") || isWithinNodeModules(target) {
		return "", false
	}
	for _, candidate := range packageFieldCandidates(written, target) {
		if isRegularFile(snapshot, candidate) {
			return candidate, true
		}
	}
	return "", false
}

// packageFieldCandidates are the files tsc reads for a package.json tsconfig field, in order, checked with
// tsc --showConfig (#1154): a name ending in ".json" is that file and then that name with ".json" added, any other name
// is that name with ".json" added, and otherwise, or after it, the directory's tsconfig.json; a name that ends in a slash,
// or that is the repository root, is only the directory. An extensionless file and an upper-case ".JSON" are not read.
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

// packageTSConfigField is the string in a package.json's tsconfig field, or "" when the file, the field or a string there is missing.
func packageTSConfigField(snapshot fs.FS, manifestPath string) string {
	info, err := fs.Stat(snapshot, manifestPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxTSSidecarExtendsConfigBytes {
		return ""
	}
	content, err := fs.ReadFile(snapshot, manifestPath)
	if err != nil {
		return ""
	}
	var manifest struct {
		TSConfig any `json:"tsconfig"`
	}
	if json.Unmarshal(content, &manifest) != nil {
		return ""
	}
	field, _ := manifest.TSConfig.(string)
	return field
}
