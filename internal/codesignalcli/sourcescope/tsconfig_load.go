package sourcescope

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// resolveTSConfigExtends applies config's extends chain. Patterns config declares itself shall already be relative to
// snapshotRoot; patterns it inherits are rebased to the base that declared them. A base that cannot be resolved (an npm
// package, a target outside the snapshot, a name the project analysis is not sent, a cycle) contributes nothing and ends
// the chain: TypeScript reports it and still applies the config's own patterns, so the config is kept rather than
// dropped. tsconfig is attacker-influenced, and no base is read from outside the snapshot.
func resolveTSConfigExtends(snapshotRoot, dir, configPath string, config tsConfig) tsConfig {
	visited := map[string]bool{filepath.Clean(configPath): true}
	currentDir, extends := dir, config.Extends
	for extends != "" {
		base, baseDir, basePath, ok := resolveExtendedTSConfig(snapshotRoot, currentDir, extends)
		if !ok || visited[basePath] {
			return config
		}
		visited[basePath] = true

		config = applyTSConfigBase(config, snapshotRoot, baseDir, dir, base)
		currentDir, extends = baseDir, base.Extends
	}
	return config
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
	if err := json.Unmarshal(stripJSONCComments(bytes.TrimPrefix(data, utf8ByteOrderMark)), &config); err != nil {
		return tsConfig{}, false, nil
	}
	return config, true, nil
}

var utf8ByteOrderMark = []byte{0xEF, 0xBB, 0xBF}
