package projectmodel

import (
	"encoding/base64"
	"path"
	"strings"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

// tsconfigTextsOf returns the tsconfig*.json files the sidecar was sent, by path. A file that does not decode is left out,
// so no name is given for a config the scan could not read.
func tsconfigTextsOf(files []projectbridge.ProjectFile) map[string][]byte {
	texts := map[string][]byte{}
	for _, file := range files {
		if !strings.HasPrefix(path.Base(file.Path), "tsconfig") || !strings.HasSuffix(file.Path, ".json") {
			continue
		}
		if content, err := base64.StdEncoding.DecodeString(file.ContentB64); err == nil {
			texts[file.Path] = content
		}
	}
	return texts
}
