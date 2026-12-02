package sourcescope

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
)

// resolveTSConfigExtends fills what config leaves unset from its extends bases. Patterns config declares itself shall
// already be relative to snapshotRoot; patterns it inherits are rebased to the base that declared them. A base that
// cannot be resolved (an npm package, a target outside the snapshot, a name the project analysis is not sent, a cycle)
// contributes nothing: TypeScript reports it and still applies the config's own patterns, so the config is kept rather
// than dropped. tsconfig is attacker-influenced, and no base is read from outside the snapshot.
func resolveTSConfigExtends(snapshotRoot, dir, configPath string, config tsConfig) tsConfig {
	stack := map[string]bool{filepath.Clean(configPath): true}
	return fillFromBases(config, snapshotRoot, dir, dir, config.Extends, stack)
}

// fillFromBases fills what config leaves unset from each base, the last base first: of several bases, a later one wins
// over an earlier one, and each base brings the bases it extends.
func fillFromBases(config tsConfig, snapshotRoot, currentDir, configDir string, bases []string, stack map[string]bool) tsConfig {
	for i := len(bases) - 1; i >= 0; i-- {
		config.refusedByLink = config.refusedByLink || extendsRefusedByLink(snapshotRoot, currentDir, bases[i])
		if inherited, ok := resolvedBase(snapshotRoot, currentDir, configDir, bases[i], stack); ok {
			config = fillUnset(config, inherited)
			config.refusedByLink = config.refusedByLink || inherited.refusedByLink
		}
	}
	return config
}

func resolvedBase(snapshotRoot, currentDir, configDir, extends string, stack map[string]bool) (tsConfig, bool) {
	base, baseDir, basePath, ok := resolveExtendedTSConfig(snapshotRoot, currentDir, extends)
	if !ok || stack[basePath] {
		return tsConfig{}, false
	}
	onPath := maps.Clone(stack)
	onPath[basePath] = true
	own := rebasedPatterns(base, snapshotRoot, baseDir, configDir)
	return fillFromBases(own, snapshotRoot, baseDir, configDir, base.Extends, onPath), true
}

// readTSConfigFile does not follow extends. A missing file is ok=false and other I/O errors are returned. A file that
// cannot be parsed is an empty config, as TypeScript reads it: the project analysis then lists the default include, so
// dropping the config would label listed files unknown.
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
		return tsConfig{}, true, nil
	}
	return config.withSlashes(), true, nil
}

var utf8ByteOrderMark = []byte{0xEF, 0xBB, 0xBF}
