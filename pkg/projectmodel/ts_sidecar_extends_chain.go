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

// extendsWalk is the state of one walk: the paths already forwarded or queued, and how many targets were admitted.
type extendsWalk struct {
	seen  map[string]bool
	added int
}

// withExtendsTargets adds the in-repository extends targets that the collected tsconfig files reach, following chains
// through a visited set, so a cycle is forwarded once. Roots do not limit this, because a base outside the roots still
// shapes the program.
func withExtendsTargets(snapshot fs.FS, paths []string) []string {
	walk := &extendsWalk{seen: make(map[string]bool, len(paths))}
	var queue []string
	for _, p := range paths {
		walk.seen[p] = true
		if isTSConfigBasename(path.Base(p)) {
			queue = append(queue, p)
		}
	}
	for len(queue) > 0 {
		config := queue[0]
		queue = queue[1:]
		admitted := walk.admit(extendsTargetsOf(snapshot, config))
		paths = append(paths, admitted...)
		queue = append(queue, admitted...)
	}
	sort.Strings(paths)
	return paths
}

// admit returns the targets not yet seen, marking each one seen, until the cap is reached.
func (w *extendsWalk) admit(targets []string) []string {
	var admitted []string
	for _, target := range targets {
		if w.seen[target] || w.added >= maxTSSidecarExtendsTargets {
			continue
		}
		w.seen[target] = true
		admitted = append(admitted, target)
		w.added++
	}
	return admitted
}

func isTSConfigBasename(base string) bool {
	return strings.HasPrefix(base, "tsconfig") && strings.HasSuffix(base, ".json")
}
