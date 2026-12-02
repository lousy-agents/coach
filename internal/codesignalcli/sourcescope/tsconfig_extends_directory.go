package sourcescope

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// directoryTSConfigTarget is the config TypeScript reads for an extends of "." or "..", which it resolves as a directory:
// the file the directory's package.json names in its tsconfig field, read as an extends path, and the directory's
// tsconfig.json when the field is absent, is not a string, or names no file. The project analysis resolves the same two
// spellings the same way (#1155), so the two readers select the same files (#1159).
func directoryTSConfigTarget(snapshotRoot, directory string) string {
	if field := packageJSONTSConfigField(snapshotRoot, filepath.Join(directory, "package.json")); field != "" && !filepath.IsAbs(field) {
		written := strings.ReplaceAll(field, `\`, "/")
		target := filepath.Join(directory, filepath.FromSlash(written))
		if named, found := firstFile(packageFieldCandidates(written, target)); found {
			return named
		}
	}
	return filepath.Join(directory, "tsconfig.json")
}

func firstFile(candidates []string) (string, bool) {
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

// packageFieldCandidates are the files tsc 7.0.2 reads for a package.json tsconfig field, in order (the same rules as
// pkg/projectmodel's, which both were checked against tsc --showConfig): a name ending in ".json" is that file and then
// that name with ".json" added, any other name is that name with ".json" added, and otherwise, or after it, the directory's
// tsconfig.json; a name that ends in a slash is only the directory. An extensionless file and an upper-case ".JSON" are not
// read.
func packageFieldCandidates(written, target string) []string {
	asDirectory := filepath.Join(target, "tsconfig.json")
	switch {
	case strings.HasSuffix(written, "/"):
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
