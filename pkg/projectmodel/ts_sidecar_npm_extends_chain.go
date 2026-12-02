package projectmodel

import (
	"encoding/json"
	"io/fs"
)

// configNamingExtendsBase walks the relative extends chain from start, each config once, and returns the first config that
// names spec as an extends base.
func configNamingExtendsBase(snapshot fs.FS, start, spec string) (string, bool) {
	walk := &extendsChainWalk{snapshot: snapshot, seen: map[string]bool{start: true}}
	queue := []string{start}
	for len(queue) > 0 && len(walk.seen) <= maxTSSidecarExtendsTargets {
		config := queue[0]
		queue = queue[1:]
		if configNamesSpec(snapshot, config, spec) {
			return config, true
		}
		queue = append(queue, walk.unseenTargets(config)...)
	}
	return "", false
}

type extendsChainWalk struct {
	snapshot fs.FS
	seen     map[string]bool
}

// unseenTargets returns the relative extends targets of config that the walk has not met, marking each one met.
func (w *extendsChainWalk) unseenTargets(config string) []string {
	var unseen []string
	for _, target := range extendsTargetsOf(w.snapshot, config) {
		if !w.seen[target] {
			w.seen[target] = true
			unseen = append(unseen, target)
		}
	}
	return unseen
}

func configNamesSpec(snapshot fs.FS, configPath, spec string) bool {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || info.Size() > maxTSSidecarExtendsConfigBytes {
		return false
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return false
	}
	for _, quoted := range extendsRawSpecs(content) {
		var named string
		if json.Unmarshal([]byte(`"`+string(quoted)+`"`), &named) == nil && named == spec {
			return true
		}
	}
	return false
}
