package sourcescope

import "encoding/json"

// PathAliases is the paths table that a tsconfig.json states itself, and the directory its targets start from,
// relative to the file's own. A file that is not a readable configuration states none.
func PathAliases(data []byte) (baseURL string, paths map[string][]string) {
	var config struct {
		CompilerOptions struct {
			BaseURL string              `json:"baseUrl"`
			Paths   map[string][]string `json:"paths"`
		} `json:"compilerOptions"`
	}
	if json.Unmarshal(stripTrailingCommas(stripJSONCComments(data)), &config) != nil {
		return "", nil
	}
	return config.CompilerOptions.BaseURL, config.CompilerOptions.Paths
}
