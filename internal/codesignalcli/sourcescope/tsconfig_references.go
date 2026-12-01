package sourcescope

import (
	"path/filepath"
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
	queue := referencedConfigPaths(resolvedDir, referenceSource{dir: resolvedDir, references: root.References})
	set := tsConfigSet{root}
	for len(queue) > 0 {
		configPath := queue[0]
		queue = queue[1:]
		if visited[configPath] {
			continue
		}
		visited[configPath] = true
		config, references, ok := loadReferencedTSConfig(resolvedDir, configPath)
		if !ok {
			continue
		}
		set = append(set, config)
		queue = append(queue, referencedConfigPaths(resolvedDir, referenceSource{dir: filepath.Dir(configPath), references: references})...)
	}
	return set, true, nil
}

type referenceSource struct {
	dir        string
	references []tsReference
}

// referencedConfigPaths is the config each of source's references names, for those inside the snapshot.
func referencedConfigPaths(snapshotRoot string, source referenceSource) []string {
	var paths []string
	for _, reference := range source.references {
		if configPath, ok := resolveTSConfigReference(snapshotRoot, source.dir, reference.Path); ok {
			paths = append(paths, configPath)
		}
	}
	return paths
}
