package sourcescope

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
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
	return set, len(set) > 0, nil
}

// snapshotTSConfigPaths is every file named exactly tsconfig.json in the snapshot that stays inside it, in sorted path
// order, leaving out node_modules and directories whose names start with a dot, as the project analysis does.
func snapshotTSConfigPaths(snapshotRoot string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(snapshotRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != snapshotRoot && (entry.Name() == "node_modules" || strings.HasPrefix(entry.Name(), ".")) {
			return filepath.SkipDir
		}
		if !entry.IsDir() && entry.Name() == "tsconfig.json" {
			if resolved, ok := withinSnapshot(snapshotRoot, path); ok {
				paths = append(paths, resolved)
			}
		}
		return nil
	})
	sort.Strings(paths)
	return paths, err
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
