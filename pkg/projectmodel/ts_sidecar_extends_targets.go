package projectmodel

import (
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The repository chooses the names of extends targets, so the collector caps how many it forwards and how many bytes it
// reads to find them. A config past the byte cap is not followed; the sidecar then reports the base it cannot read.
const (
	maxTSSidecarExtendsTargets     = 256
	maxTSSidecarExtendsConfigBytes = 1 << 20
)

// extendsValue matches a string "extends" value. It also matches inside a comment, which only over-forwards a file the
// sidecar never reads, because the sidecar parses the config.
var extendsValue = regexp.MustCompile(`"extends"\s*:\s*"((?:[^"\\]|\\.)*)"`)

// withExtendsTargets adds the in-repository extends targets that the collected tsconfig files reach, following chains
// through a visited set. A target is a relative path that stays inside the snapshot and is not under node_modules, the
// same targets sourcescope resolves. Roots do not limit this, because a base outside the roots still shapes the program.
func withExtendsTargets(snapshot fs.FS, paths []string) []string {
	seen := make(map[string]bool, len(paths))
	var queue []string
	for _, p := range paths {
		seen[p] = true
		if isTSConfigBasename(path.Base(p)) {
			queue = append(queue, p)
		}
	}
	added := 0
	for len(queue) > 0 && added < maxTSSidecarExtendsTargets {
		config := queue[0]
		queue = queue[1:]
		for _, target := range extendsTargetsOf(snapshot, config) {
			if seen[target] || added >= maxTSSidecarExtendsTargets {
				continue
			}
			seen[target] = true
			paths = append(paths, target)
			queue = append(queue, target)
			added++
		}
	}
	sort.Strings(paths)
	return paths
}

func isTSConfigBasename(base string) bool {
	return strings.HasPrefix(base, "tsconfig") && strings.HasSuffix(base, ".json")
}

// extendsTargetsOf returns the snapshot paths that the config at configPath extends, resolved as sourcescope resolves them:
// relative to the config's directory, with ".json" appended when the literal path is not a file.
func extendsTargetsOf(snapshot fs.FS, configPath string) []string {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxTSSidecarExtendsConfigBytes {
		return nil
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return nil
	}
	var targets []string
	for _, match := range extendsValue.FindAllSubmatch(content, -1) {
		spec, err := strconv.Unquote(`"` + string(match[1]) + `"`)
		if err != nil || !isRelativeExtendsSpec(spec) {
			continue
		}
		if target, ok := resolveExtendsTarget(snapshot, path.Dir(configPath), spec); ok {
			targets = append(targets, target)
		}
	}
	return targets
}

func isRelativeExtendsSpec(spec string) bool {
	return strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../")
}

func resolveExtendsTarget(snapshot fs.FS, dir, spec string) (string, bool) {
	target := path.Join(dir, spec)
	if target == "." || target == ".." || strings.HasPrefix(target, "../") || isWithinNodeModules(target) {
		return "", false
	}
	candidates := []string{target}
	if !strings.HasSuffix(target, ".json") {
		candidates = append(candidates, target+".json")
	}
	for _, candidate := range candidates {
		if info, err := fs.Stat(snapshot, candidate); err == nil && info.Mode().IsRegular() {
			return candidate, true
		}
	}
	return "", false
}
