package projectmodel

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
)

// resolveExtendsTarget resolves a relative extends spec from dir to a snapshot path, as sourcescope does: the literal path,
// or the path with ".json" appended when the literal path is not a file. A target outside the snapshot, or under
// node_modules, is never forwarded.
func resolveExtendsTarget(snapshot fs.FS, dir, spec string) (string, bool) {
	if spec == "." || spec == ".." {
		return resolveDirectoryExtends(snapshot, path.Join(dir, spec))
	}
	target := path.Join(dir, spec)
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

func isForwardableTarget(target string) bool {
	return target != "." && target != ".." && !isWithinNodeModules(target)
}

func extendsCandidates(target string) []string {
	if strings.HasSuffix(target, ".json") {
		return []string{target}
	}
	return []string{target, target + ".json"}
}

func isRegularFile(snapshot fs.FS, p string) bool {
	info, err := fs.Stat(snapshot, p)
	return err == nil && info.Mode().IsRegular()
}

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
