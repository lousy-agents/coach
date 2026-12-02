package projectmodel

import (
	"io/fs"
	"path"
	"sort"
	"strings"
)

// The repository chooses the names of extends targets, so the collector caps how many it forwards. A target past the cap
// is not forwarded, and the sidecar then reports the base it cannot read.
const maxTSSidecarExtendsTargets = 256

// withExtendsTargets adds the in-repository extends targets that the collected tsconfig files reach, following chains
// through a visited set, so a cycle is forwarded once. Roots do not limit this, because a base outside the roots still
// shapes the program.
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
	for len(queue) > 0 {
		config := queue[0]
		queue = queue[1:]
		var admitted []string
		admitted, added = admitExtendsTargets(extendsTargetsOf(snapshot, config), seen, added)
		paths = append(paths, admitted...)
		queue = append(queue, admitted...)
	}
	sort.Strings(paths)
	return paths
}

// admitExtendsTargets returns the targets not yet seen, marking each one seen, until the cap is reached.
func admitExtendsTargets(targets []string, seen map[string]bool, added int) ([]string, int) {
	var admitted []string
	for _, target := range targets {
		if seen[target] || added >= maxTSSidecarExtendsTargets {
			continue
		}
		seen[target] = true
		admitted = append(admitted, target)
		added++
	}
	return admitted, added
}

func isTSConfigBasename(base string) bool {
	return strings.HasPrefix(base, "tsconfig") && strings.HasSuffix(base, ".json")
}
