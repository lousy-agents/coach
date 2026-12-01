package sourcescope

import (
	"path/filepath"
	"strings"
)

// resolveTSConfigReference reads a reference the way the project analysis does: a path ending in .json is a file as
// written, and anything else, a trailing slash included, is a directory whose tsconfig.json is the config. The result is
// symlink-resolved and must stay inside the snapshot.
func resolveTSConfigReference(snapshotRoot, dir, reference string) (string, bool) {
	if reference == "" {
		return "", false
	}
	target := filepath.Join(dir, filepath.FromSlash(reference))
	if !strings.HasSuffix(strings.ToLower(reference), ".json") {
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

// loadReferencedTSConfig reads one config with its patterns made relative to the snapshot root, then fills whatever it
// leaves unset from its extends chain.
func loadReferencedTSConfig(snapshotRoot, configPath string) (tsConfig, []tsReference, bool) {
	config, ok, err := readTSConfigFile(configPath)
	if err != nil || !ok {
		return tsConfig{}, nil, false
	}
	dir := filepath.Dir(configPath)
	references := config.References
	config.Include = rebaseTSConfigPatterns(snapshotRoot, dir, dir, config.Include)
	config.Exclude = rebaseTSConfigPatterns(snapshotRoot, dir, dir, config.Exclude)
	if config.Files != nil {
		rebased := rebaseTSConfigPatterns(snapshotRoot, dir, dir, *config.Files)
		config.Files = &rebased
	}
	if len(config.Extends) == 0 {
		return config, references, true
	}
	return resolveTSConfigExtends(snapshotRoot, dir, configPath, config), references, true
}
