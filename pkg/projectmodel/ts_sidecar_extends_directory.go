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
	target := path.Join(directory, strings.ReplaceAll(field, "\\", "/"))
	if !isForwardableTarget(target) {
		return "", false
	}
	for _, candidate := range extendsCandidates(target) {
		if isRegularFile(snapshot, candidate) {
			return candidate, true
		}
	}
	return "", false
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
