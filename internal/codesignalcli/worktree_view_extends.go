package codesignalcli

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/internal/codesignalcli/worktreeoverlay"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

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

// withPendingFiles is snapshot with each pending .json path that it lacks shown as an empty file. A base the working tree
// adds is in no revision, and the collector resolves an extends spec only to a file that exists, so without the stub an
// untracked base is never a target. The stub is read for existence only: the overlay reads the real file afterwards.
func withPendingFiles(snapshot fs.FS, pending []string) fs.FS {
	stubs := fstest.MapFS{}
	for _, name := range pending {
		if strings.HasSuffix(name, ".json") {
			stubs[name] = &fstest.MapFile{}
		}
	}
	return stubbedSnapshot{base: snapshot, stubs: stubs}
}

type stubbedSnapshot struct {
	base  fs.FS
	stubs fstest.MapFS
}

func (s stubbedSnapshot) Open(name string) (fs.File, error) {
	file, err := s.base.Open(name)
	if err == nil {
		return file, nil
	}
	if _, stubbed := s.stubs[name]; stubbed {
		return s.stubs.Open(name)
	}
	return nil, err
}

// tsconfigPaths are the files named tsconfig*.json in snapshot outside node_modules, the starting points of the sidecar's
// extends walk.
func tsconfigPaths(snapshot fs.FS) []string {
	var paths []string
	_ = fs.WalkDir(snapshot, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case entry.IsDir() && entry.Name() == "node_modules":
			return fs.SkipDir
		case !entry.IsDir() && strings.HasPrefix(path.Base(name), "tsconfig") && strings.HasSuffix(name, ".json"):
			paths = append(paths, name)
		}
		return nil
	})
	return paths
}
