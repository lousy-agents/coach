package doctor_test

import (
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// everyDeadPath returns each path that leads to a link to nothing in tree, by any way through folders and links that enters
// no folder twice, with the link's own path.
func everyDeadPath(tree fstest.MapFS) map[string]string {
	search := deadPathSearch{tree: tree, found: map[string]string{}}
	search.enter("", "", nil)
	return search.found
}

type deadPathSearch struct {
	tree  fstest.MapFS
	found map[string]string
}

// enter looks below the real folder real, which stands at the path at; both end in "/" but for the root.
func (s deadPathSearch) enter(at, real string, inside []string) {
	for name, entry := range s.tree {
		rest, isBelow := strings.CutPrefix(name, real)
		if !isBelow || entry.Mode.Type() == 0 {
			continue
		}
		target := path.Join(path.Dir(name), string(entry.Data))
		switch {
		case string(entry.Data) == "gone":
			s.found[at+rest] = name
		case !slices.Contains(inside, target):
			s.enter(at+rest+"/", target+"/", append(slices.Clone(inside), target))
		}
	}
}
