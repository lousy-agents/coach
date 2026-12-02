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
func directoryTSConfigTarget(directory string) string {
	if field := packageJSONTSConfigField(filepath.Join(directory, "package.json")); field != "" && !filepath.IsAbs(field) {
		candidate := resolveTSConfigExtendsTarget(filepath.Join(directory, filepath.FromSlash(strings.ReplaceAll(field, `\`, "/"))))
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return filepath.Join(directory, "tsconfig.json")
}

// packageJSONTSConfigField is the string in a package.json's tsconfig field, or "" when the file, the field or a string
// there is missing.
func packageJSONTSConfigField(manifestPath string) string {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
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
