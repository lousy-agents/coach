package sourcescope

import (
	"os"
	"path/filepath"
	"strings"
)

// tsConfigSet is the root tsconfig.json and the configs reachable from it through "references". A file is in the set's
// program when any config selects it, because each referenced config is a project of its own (#628).
type tsConfigSet []tsConfig

func (set tsConfigSet) selects(path string) bool {
	for _, config := range set {
		if config.selects(path) {
			return true
		}
	}
	return false
}

// loadTSConfigSet reads the root config as loadTSConfig does, then follows references breadth-first. A reference that
// names no readable config, leaves the snapshot, or repeats one already read contributes nothing and never fails the
// load: tsconfig is attacker-influenced, and the root alone is still a valid reading.
func loadTSConfigSet(dir string) (tsConfigSet, bool, error) {
	root, ok, err := loadTSConfig(dir)
	if err != nil || !ok {
		return nil, false, err
	}
	resolvedDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return tsConfigSet{root}, true, nil
	}
	visited := map[string]bool{filepath.Join(resolvedDir, "tsconfig.json"): true}
	queue := []referenceSource{{dir: resolvedDir, references: root.References}}
	set := tsConfigSet{root}
	for len(queue) > 0 {
		source := queue[0]
		queue = queue[1:]
		for _, found := range readReferences(resolvedDir, source, visited) {
			set = append(set, found.config)
			queue = append(queue, found.next)
		}
	}
	return set, true, nil
}

type referenceSource struct {
	dir        string
	references []tsReference
}

type referencedConfig struct {
	config tsConfig
	next   referenceSource
}

// readReferences loads each config source references that is inside the snapshot and not yet visited.
func readReferences(snapshotRoot string, source referenceSource, visited map[string]bool) []referencedConfig {
	var found []referencedConfig
	for _, reference := range source.references {
		configPath, ok := resolveTSConfigReference(snapshotRoot, source.dir, reference.Path)
		if !ok || visited[configPath] {
			continue
		}
		visited[configPath] = true
		config, references, ok := loadReferencedTSConfig(snapshotRoot, configPath)
		if ok {
			found = append(found, referencedConfig{config: config, next: referenceSource{dir: filepath.Dir(configPath), references: references}})
		}
	}
	return found
}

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
	resolved, err := filepath.EvalSymlinks(target)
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
