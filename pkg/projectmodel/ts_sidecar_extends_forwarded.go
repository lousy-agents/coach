package projectmodel

import (
	"io/fs"
	"path"
	"slices"
)

// ForwardedExtendsTargets is the in-repository files the TypeScript sidecar is sent because the tsconfig files in configs
// extend them, directly or through other bases, and that are not among configs themselves. A caller that overlays
// uncommitted files asks it which of the changed ones the sidecar will read, so the answer follows the collector's own rule.
func ForwardedExtendsTargets(snapshot fs.FS, configs []string) []string {
	var targets []string
	for _, forwarded := range withExtendsTargets(snapshot, slices.Clone(configs)) {
		if !slices.Contains(configs, forwarded) {
			targets = append(targets, path.Clean(forwarded))
		}
	}
	return targets
}
