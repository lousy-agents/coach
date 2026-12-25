package doctor

import (
	"path"
	"unicode/utf8"
)

// numbered returns the number of the path segment names in the folder resolved so far, and false once it has ended the
// resolution, at a name that is not UTF-8 or, for a check's lookup, where nothing is. That comes before the path gets a
// number, because a file can hold any number of targets that name nothing, and numbers are kept for the whole run
// (consensus panel round 18, Q5).
func (r *linkResolution) numbered(segment string) (int32, bool) {
	if node, stepped := r.w.paths.lastChild(r.at, segment); stepped {
		return node, true
	}
	if !utf8.ValidString(segment) {
		r.refuseName()
		return 0, false
	}
	if !r.forImport || !r.isMissing(segment) {
		return r.w.paths.child(r.at, segment), true
	}
	return 0, false
}

// isMissing ends the resolution at a segment with nothing by that name, or one longer than names can be, or whose lookup
// must stop the run, and reports whether it did.
func (r *linkResolution) isMissing(segment string) bool {
	if _, numbered := r.w.paths.ids[nodeKey{parent: r.at, name: segment}]; numbered {
		return false
	}
	at := joinRepoPath(r.w.paths.nodes[r.at].path, segment)
	fact, ok := r.w.lookUp(at)
	switch {
	case !ok:
		r.stop()
		return true
	case fact.reason == ReasonNotExist, fact.refusedAsTooLong(segment):
		r.failLookup(fact, at, segment)
		return true
	}
	return false
}

// missingPath returns the path a resolution that ended at a missing name was on its way to.
func (r *linkResolution) missingPath() string {
	at := path.Join(r.failed, r.text.unread())
	for i := len(r.rest) - 1; i >= 0; i-- {
		at = path.Join(at, r.rest[i].unread())
	}
	if isOutside(at) {
		return ""
	}
	return at
}

// unread returns the text not read yet.
func (c textCursor) unread() string { return c.text[min(c.read, len(c.text)):] }
