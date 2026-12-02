package projectmodel

import (
	"encoding/json"
	"io/fs"
)

// configNamingExtendsBase walks the relative extends chain from start, each config once, and returns the first config that
// names spec as an extends base.
func configNamingExtendsBase(snapshot fs.FS, start, spec string) (string, bool) {
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 && len(seen) <= maxTSSidecarExtendsTargets {
		config := queue[0]
		queue = queue[1:]
		if configNamesSpec(snapshot, config, spec) {
			return config, true
		}
		queue = append(queue, unseenTargets(snapshot, config, seen)...)
	}
	return "", false
}

// unseenTargets returns the relative extends targets of config that the walk has not met, marking each one met.
func unseenTargets(snapshot fs.FS, config string, seen map[string]bool) []string {
	var unseen []string
	for _, target := range extendsTargetsOf(snapshot, config) {
		if !seen[target] {
			seen[target] = true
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
