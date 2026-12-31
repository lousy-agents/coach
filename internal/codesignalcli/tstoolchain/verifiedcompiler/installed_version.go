package verifiedcompiler

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

func readTypescriptVersionAt(packageDir string) (version string, exists, unreadable bool) {
	data, err := boundedfs.ReadFile(packageDir, "package.json", boundedfs.MaxConfigBytes)
	if err != nil {
		return "", false, !errors.Is(err, os.ErrNotExist)
	}
	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil || manifest.Version == "" {
		return "", false, true
	}
	return manifest.Version, true, false
}
