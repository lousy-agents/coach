package sourcescope

import (
	"encoding/json"
	"path"
	"path/filepath"
)

// directoryTSConfigTarget is the config TypeScript reads for an extends of "." or "..", which it resolves as a directory:
// the file the directory's package.json names in its tsconfig field, read as an extends path, and the directory's
// tsconfig.json when the field is absent, is not a string, or names no file. It applies the rules the project analysis
// applies (#1155) to the same names, so the two readers select the same files (#1159): a target outside the snapshot or
// under node_modules is never looked up, and a file that is not a regular file is not one.
func directoryTSConfigTarget(snapshotRoot, directory string) string {
	switch relative, outcome := packageFieldTarget(snapshotRoot, directory); outcome {
	case fieldNamesAConfig:
		return filepath.Join(snapshotRoot, filepath.FromSlash(relative))
	case fieldStopsAtALink:
		return ""
	}
	return fallbackTSConfig(snapshotRoot, directory)
}

// fallbackTSConfig is the directory's tsconfig.json when the field names nothing. The project analysis reads a symlink as
// its link text, so a tsconfig.json that is one, or that is reached through one, is not a config: the answer is no config,
// which an empty path is.
func fallbackTSConfig(snapshotRoot, directory string) string {
	resolvedRoot, relative, ok := snapshotRelativeDirectory(snapshotRoot, directory)
	if !ok || !isRegularPath(resolvedRoot, path.Join(relative, "tsconfig.json")) {
		return ""
	}
	return filepath.Join(directory, "tsconfig.json")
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
