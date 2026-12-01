package sourcescope

import (
	"os"
	"path/filepath"
	"strings"
)

// resolveTSConfigReference follows tsc: a directory names its tsconfig.json, a file is used as written. The result is
// symlink-resolved and must stay inside the snapshot.
func resolveTSConfigReference(snapshotRoot, dir, reference string) (string, bool) {
	if reference == "" {
		return "", false
	}
	target := filepath.Join(dir, filepath.FromSlash(reference))
	if info, err := os.Stat(target); err == nil && info.IsDir() {
		target = filepath.Join(target, "tsconfig.json")
	}
	return withinSnapshot(snapshotRoot, target)
}

// withinSnapshot is the symlink-resolved path, when it stays inside snapshotRoot.
func withinSnapshot(snapshotRoot, path string) (string, bool) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(snapshotRoot, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.Clean(resolved), true
}

// loadReferencedTSConfig reads one referenced config with its patterns made relative to the snapshot root, then fills
// whatever it leaves unset from its extends chain.
func loadReferencedTSConfig(snapshotRoot, configPath string) (tsConfig, []tsReference, bool) {
	config, ok, err := readTSConfigFile(configPath)
	if err != nil || !ok {
		return tsConfig{}, nil, false
	}
	dir := filepath.Dir(configPath)
	references := config.References
	config.Include = rebaseTSConfigPatterns(snapshotRoot, dir, config.Include)
	config.Exclude = rebaseTSConfigPatterns(snapshotRoot, dir, config.Exclude)
	if config.Files != nil {
		rebased := rebaseTSConfigPatterns(snapshotRoot, dir, *config.Files)
		config.Files = &rebased
	}
	if config.Extends == "" {
		return config, references, true
	}
	resolved, ok, err := resolveTSConfigExtends(snapshotRoot, dir, configPath, config)
	if err != nil || !ok {
		return tsConfig{}, nil, false
	}
	return resolved, references, true
}
