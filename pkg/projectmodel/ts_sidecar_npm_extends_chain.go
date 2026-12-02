package projectmodel

import (
	"encoding/json"
	"io/fs"
)

// extendsSpecMatcher decides whether the extends spec written in config is the base a diagnostic is about.
type extendsSpecMatcher func(config, spec string) bool

// configNamingExtendsBase walks the relative extends chain from start, each config once, and returns the first config that
// writes an extends spec the matcher accepts, with that spec as written.
func configNamingExtendsBase(snapshot fs.FS, start string, matches extendsSpecMatcher) (config, spec string, ok bool) {
	walk := &extendsChainWalk{snapshot: snapshot, seen: map[string]bool{start: true}}
	queue := []string{start}
	for len(queue) > 0 && len(walk.seen) <= maxTSSidecarExtendsTargets {
		current := queue[0]
		queue = queue[1:]
		if named, found := namedExtendsSpec(snapshot, current, matches); found {
			return current, named, true
		}
		queue = append(queue, walk.unseenTargets(current)...)
	}
	return "", "", false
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

func namedExtendsSpec(snapshot fs.FS, configPath string, matches extendsSpecMatcher) (string, bool) {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || info.Size() > maxTSSidecarExtendsConfigBytes {
		return "", false
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return "", false
	}
	for _, quoted := range extendsRawSpecs(content) {
		var named string
		if json.Unmarshal([]byte(`"`+string(quoted)+`"`), &named) == nil && matches(configPath, named) {
			return named, true
		}
	}
	return "", false
}
