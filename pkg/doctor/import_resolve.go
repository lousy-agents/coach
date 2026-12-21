package doctor

import (
	"io/fs"
	"strings"
)

// importTarget is where an import's path leads: an EdgeStatus, and for a target inside the tree its real path, with
// no symbolic link in it, and its type.
type importTarget struct {
	status EdgeStatus
	real   string
	mode   fs.FileMode
}

// resolveImportTarget resolves target, an import's unescaped path, from dir, the real folder of the file that holds
// it, as Claude Code resolves it: a home or absolute path is outside the tree and never looked at (DR-7, AC-5.3); any
// other is resolved one segment at a time, as the kernel resolves it, through the walk's own link resolution, so a
// link along the way is followed and one that leads out of the tree is never followed out of it (docs/doctor/spec.md,
// "Imports"). It returns false when the run must stop.
func (w *walker) resolveImportTarget(dir, target string) (importTarget, bool) {
	switch {
	case target == "~" || strings.HasPrefix(target, "~/"):
		return importTarget{status: EdgeHome}, true
	case strings.HasPrefix(target, "/"):
		return importTarget{status: EdgeAbsolute}, true
	}
	r := linkResolution{w: w, at: w.paths.folder(dir), mode: fs.ModeDir, text: textCursor{text: target}, budget: maxLinkTextBytes}
	for !r.done {
		segment, more := r.next()
		if !more {
			return w.classifyResolved(w.paths.nodes[r.at].path, r.mode), true
		}
		r.step(segment)
	}
	if r.stopped {
		return importTarget{}, false
	}
	return importTargetOf(r.answer, r.hops > 0), true
}

// importTargetOf gives the status of a resolution that ended before its last segment: outside the tree, by its own ..
// segments or by a link's text, or at a reason.
func importTargetOf(answer linkTarget, followedLink bool) importTarget {
	switch {
	case answer.outside != "" && followedLink:
		return importTarget{status: EdgeSymlinkOutside}
	case answer.outside != "":
		return importTarget{status: EdgePathTraversal}
	case answer.reason == ReasonNotExist || answer.reason == ReasonLoop:
		return importTarget{status: EdgeMissingTarget}
	}
	return importTarget{status: EdgeUnreadable}
}

// classifyResolved gives the status of a resolution that reached real, a path with no link in it, of type mode. A
// regular file is EdgeOK until it is read.
func (w *walker) classifyResolved(real string, mode fs.FileMode) importTarget {
	if mode.Type() == 0 {
		return importTarget{status: EdgeOK, real: real, mode: mode}
	}
	return importTarget{status: EdgeNotRegular, real: real, mode: mode}
}
