package noshow_test

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// pendingEdits are what a caller hands to Overlay.
type pendingEdits struct {
	contents map[string][]byte
	deleted  []string
}

// randomEdits returns edits that tree has a place for, and tree as it is once they are made on disk.
func randomEdits(random *rand.Rand, tree fstest.MapFS) (pendingEdits, fstest.MapFS) {
	edits, after := pendingEdits{contents: map[string][]byte{}}, maps.Clone(tree)
	names := append(slices.Sorted(maps.Keys(tree)), "new.md", "docs/new/n.md", "p/x/y.md")
	for range random.IntN(3) {
		name := pickOne(random, names)
		edits.deleted = append(edits.deleted, name)
		deleteAt(after, path.Join(realIn(tree, path.Dir(name)), path.Base(name)))
	}
	written := map[string]bool{}
	for i := range random.IntN(4) {
		name := pickOne(random, names)
		real := realIn(after, name)
		if !hasPlaceFor(after, real) || written[real] || isBelowAny(name, edits.contents) {
			continue
		}
		written[real] = true
		edits.contents[name] = fmt.Appendf(nil, "edit %d", i)
		after[real] = &fstest.MapFile{Data: edits.contents[name], Mode: 0o644}
		addFoldersAbove(after, real)
	}
	return edits, after
}

func deleteAt(tree fstest.MapFS, real string) {
	maps.DeleteFunc(tree, func(at string, _ *fstest.MapFile) bool { return at == real || strings.HasPrefix(at, real+"/") })
}

func isBelowAny(name string, contents map[string][]byte) bool {
	for other := range contents {
		if strings.HasPrefix(name, other+"/") || strings.HasPrefix(other, name+"/") {
			return true
		}
	}
	return false
}

// hasPlaceFor reports a real path in tree where a file is or can be made.
func hasPlaceFor(tree fstest.MapFS, real string) bool {
	if real == "" || real == "." || strings.HasPrefix(real, "../") {
		return false
	}
	if entry, found := tree[real]; found && !entry.Mode.IsRegular() {
		return false
	}
	for at := path.Dir(real); at != "."; at = path.Dir(at) {
		if entry, found := tree[at]; found && !entry.Mode.IsDir() {
			return false
		}
	}
	return true
}
