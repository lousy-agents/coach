package doctor_test

import (
	"path"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// bruteLoudness walks every path below a link the plain way, entering each real folder at most twice on one path.
type bruteLoudness struct {
	r      *referenceRun
	onPath map[string]int
}

// loudBelow reports whether a brute-force walk below the link at at, whose target is the real folder target, meets
// an entry that decides: through subfolders and links, skipped names aside and links to the root left out, ignoring
// max_depth and the folders a copy is inside.
func (r *referenceRun) loudBelow(at, target string) bool {
	brute := bruteLoudness{r: r, onPath: map[string]int{}}
	return brute.loudAt(at, target)
}

func (b bruteLoudness) loudAt(at, real string) bool {
	if b.onPath[real] >= 2 {
		return false
	}
	b.onPath[real]++
	defer func() { b.onPath[real]-- }()
	for _, name := range b.r.tree.keyed(real) {
		if b.r.decides(real, at, name) || b.loudThrough(at, real, name) {
			return true
		}
	}
	return false
}

func (b bruteLoudness) loudThrough(at, real, name string) bool {
	p, rp := at+"/"+name, joinPath(real, name)
	switch {
	case b.r.tree.files[rp] || doctor.SkipsName(path.Base(at), name):
		return false
	case b.r.tree.dirs[rp]:
		return b.loudAt(p, rp)
	}
	target := b.r.tree.target(rp)
	return target.isDir && target.real != "." && b.loudAt(p, target.real)
}
