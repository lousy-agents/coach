package noshow_test

import (
	"path"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// decides reports an entry that makes a copy worth making by itself: an agent file at its path, a link that would
// leave one undecided there, or a link the walk could not resolve in a folder it never listed.
func (r *referenceRun) decides(real, at, name string) bool {
	p, rp := at+"/"+name, joinPath(real, name)
	if r.tree.files[rp] {
		return noshow.IsAgentFile(p)
	}
	if r.tree.dirs[rp] || noshow.SkipsName(path.Base(at), name) {
		return false
	}
	target := r.tree.target(rp)
	switch {
	case target.real != "":
		return !target.isDir && noshow.IsAgentFile(p)
	case target.dangling(), target.outside != "":
		return noshow.MayHoldAgentFiles(p, false)
	}
	return target.unresolved != "" && !r.walked[real]
}
