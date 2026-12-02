package codesignalcli

import (
	"io/fs"
	"slices"

	"github.com/lousy-agents/coach/internal/codesignalcli/worktreeoverlay"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// layerOverCommitted lays the working tree's changed supported files and project configuration over the committed
// revision, then the changed files that a tsconfig extends.
func (v *WorktreeView) layerOverCommitted(committed fs.FS, dir string, changed []string) (fs.FS, worktreeoverlay.Outcome, []string, error) {
	candidates := overlayCandidates(changed)
	overlay, outcome, err := worktreeoverlay.New(committed, candidates, v.diskAt(dir), v.overlayOptions(dir)...)
	if err != nil {
		return nil, outcome, candidates, err
	}
	return v.withExtendsBases(committed, dir, overlay, outcome, candidates, changed)
}

// withExtendsBases lays over the head revision the changed files that a tsconfig, as the working tree has it, extends but
// that projectmodel.IsConfigInput does not name: the sidecar is sent them (#1095), so an uncommitted edit to one changes
// what it reads. Each pass can reveal a further base, because an overlaid base has bases of its own, so it repeats until a
// pass adds none. The bases it overlaid are kept in v.extendsBases, which is how the scan lists them as configuration it read.
func (v *WorktreeView) withExtendsBases(committed fs.FS, dir string, overlay fs.FS, outcome worktreeoverlay.Outcome, candidates, changed []string) (fs.FS, worktreeoverlay.Outcome, []string, error) {
	v.extendsBases = map[string]bool{}
	for range changed {
		added := changedExtendsBases(overlay, changed, candidates)
		if len(added) == 0 {
			return overlay, outcome, candidates, nil
		}
		for _, name := range added {
			v.extendsBases[name] = true
		}
		candidates = slices.Concat(candidates, added)
		var err error
		overlay, outcome, err = worktreeoverlay.New(committed, candidates, v.diskAt(dir), v.overlayOptions(dir)...)
		if err != nil {
			return nil, outcome, candidates, err
		}
	}
	return overlay, outcome, candidates, nil
}

// changedExtendsBases are the changed paths, not yet overlaid, that the tsconfig files of snapshot extend.
func changedExtendsBases(snapshot fs.FS, changed, overlaid []string) []string {
	pending := slices.DeleteFunc(slices.Clone(changed), func(name string) bool {
		return slices.Contains(overlaid, name)
	})
	if len(pending) == 0 {
		return nil
	}
	var added []string
	for _, target := range projectmodel.ForwardedExtendsTargets(withPendingFiles(snapshot, pending), tsconfigPaths(snapshot)) {
		if slices.Contains(pending, target) && !slices.Contains(added, target) {
			added = append(added, target)
		}
	}
	return added
}
