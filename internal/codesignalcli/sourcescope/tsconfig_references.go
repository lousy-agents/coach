package sourcescope

import (
	"path/filepath"
)

// tsConfigSet is every tsconfig.json in the snapshot and the configs they reference. A file is in the set's program
// when any config selects it, because each config is a project of its own, as the project analysis opens it (#628, #1087).
type tsConfigSet []tsConfig

func (set tsConfigSet) selects(path string) bool {
	for _, config := range set {
		if config.selects(path) {
			return true
		}
	}
	return false
}

// loadTSConfigSet reads each tsconfig.json in the snapshot, in sorted path order, then follows references
// breadth-first. A config that cannot be read, a reference that names no readable config, leaves the snapshot, or
// repeats one already read contributes nothing and never fails the load: tsconfig is attacker-influenced, and the
// configs that can be read are still a valid reading. The result is false when none could be.
func loadTSConfigSet(dir string) (tsConfigSet, bool, error) {
	resolvedDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, false, nil
	}
	queue, err := snapshotTSConfigPaths(resolvedDir)
	if err != nil {
		return nil, false, err
	}
	visited := map[string]bool{}
	var set tsConfigSet
	specsLeft, filesLeft := maxSnapshotTSConfigSpecs, maxSnapshotTSConfigFiles
	for len(queue) > 0 {
		configPath := queue[0]
		queue = queue[1:]
		if visited[configPath] {
			continue
		}
		visited[configPath] = true
		config, references, ok := loadReferencedTSConfig(resolvedDir, configPath)
		if !ok || config.specCount() > specsLeft || config.filesCount() > filesLeft {
			continue
		}
		specsLeft -= config.specCount()
		filesLeft -= config.filesCount()
		set = append(set, config)
		queue = append(queue, referencedConfigPaths(resolvedDir, referenceSource{dir: filepath.Dir(configPath), references: references})...)
	}
	return set, len(set) > 0, nil
}

type referenceSource struct {
	dir        string
	references []tsReference
}

// referencedConfigPaths is the config each of source's references names, for those inside the snapshot.
func referencedConfigPaths(snapshotRoot string, source referenceSource) []string {
	var paths []string
	for _, reference := range source.references {
		if configPath, ok := resolveTSConfigReference(snapshotRoot, source.dir, reference); ok {
			paths = append(paths, configPath)
		}
	}
	return paths
}
