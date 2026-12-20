package doctor_test

import (
	"path"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// below reports whether the folder an entry leads to decides: a real subfolder, or a link's target not on the path.
func (r *referenceRun) below(cut, real, at, name string, onPath []string) bool {
	p, rp := at+"/"+name, joinPath(real, name)
	if r.tree.files[rp] || doctor.SkipsName(path.Base(at), name) {
		return false
	}
	if r.tree.dirs[rp] {
		return r.search(cut, rp, p, append(slices.Clip(onPath), rp))
	}
	target := r.tree.target(rp)
	if !target.isDir || target.real == "." || slices.Contains(onPath, target.real) {
		return false
	}
	return r.search(cut, target.real, p, append(slices.Clip(onPath), target.real))
}
