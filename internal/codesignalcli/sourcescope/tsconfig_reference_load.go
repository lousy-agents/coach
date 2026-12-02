package sourcescope

import (
	"path/filepath"
	"slices"
	"strings"
)

// resolveTSConfigReference reads a reference the way the project analysis does: a path ending in .json, whatever its case,
// is a file as written, and anything else, a trailing slash included, is a directory whose tsconfig.json is the config.
// An empty path, an absolute path, a drive-letter path, a file the project analysis is not sent (one not named
// tsconfig*.json) and anything under node_modules, which it is never sent either, name no config there, so they name none
// here. The result is symlink-resolved and must stay inside the snapshot.
func resolveTSConfigReference(snapshotRoot, dir string, reference tsReference) (string, bool) {
	if reference.Path == "" || reference.Absolute {
		return "", false
	}
	target := filepath.Join(dir, filepath.FromSlash(reference.Path))
	if !strings.HasSuffix(strings.ToLower(reference.Path), ".json") {
		target = filepath.Join(target, "tsconfig.json")
	}
	if !isProjectAnalysisConfigName(filepath.Base(target)) {
		return "", false
	}
	resolved, ok := withinSnapshot(snapshotRoot, target)
	if !ok || underNodeModules(snapshotRoot, resolved) {
		return "", false
	}
	return resolved, true
}

func underNodeModules(snapshotRoot, path string) bool {
	rel, err := filepath.Rel(snapshotRoot, path)
	return err == nil && slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "node_modules")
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
	config, ok, err := readTSConfigFile(snapshotRoot, configPath)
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
	if len(config.Extends) > 0 {
		config = resolveTSConfigExtends(snapshotRoot, dir, configPath, config)
	}
	return config.withDefaultInclude(snapshotRoot, dir).withFileSet(), references, true
}

// withDefaultInclude is the config as the project analysis lists it when it names neither include nor files, even after
// extends: everything under the config's own directory, not under the repository.
func (c tsConfig) withDefaultInclude(snapshotRoot, dir string) tsConfig {
	rel, err := filepath.Rel(snapshotRoot, dir)
	if c.Include != nil || c.Files != nil || err != nil || rel == "." {
		return c
	}
	c.Include = []string{filepath.ToSlash(rel) + "/**/*"}
	return c
}
