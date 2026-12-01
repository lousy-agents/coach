package sourcescope

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// resolveTSConfigExtends applies config's extends chain. Patterns config declares itself shall already be relative to
// snapshotRoot; patterns it inherits are rebased to the base that declared them.
func resolveTSConfigExtends(snapshotRoot, dir, configPath string, config tsConfig) (tsConfig, bool, error) {
	visited := map[string]bool{filepath.Clean(configPath): true}
	currentDir, extends := dir, config.Extends
	for extends != "" {
		base, baseDir, basePath, ok := resolveExtendedTSConfig(snapshotRoot, currentDir, extends)
		if !ok || visited[basePath] {
			return tsConfig{}, false, nil
		}
		visited[basePath] = true

		config = applyTSConfigBase(config, snapshotRoot, baseDir, base)
		currentDir, extends = baseDir, base.Extends
	}
	return config, true, nil
}

// readTSConfigFile does not follow extends. Missing/malformed => ok=false;
// other I/O errors are returned.
func readTSConfigFile(path string) (tsConfig, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return tsConfig{}, false, nil
	}
	if err != nil {
		return tsConfig{}, false, fmt.Errorf("reading %s: %w", path, err)
	}
	var config tsConfig
	if err := json.Unmarshal(stripJSONCComments(data), &config); err != nil {
		return tsConfig{}, false, nil
	}
	return config, true, nil
}
