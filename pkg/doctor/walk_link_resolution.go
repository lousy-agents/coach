package doctor

import "io/fs"

const (
	// maxLinkHops is how many symbolic links one resolution follows before it calls them a loop, as Linux's
	// MAXSYMLINKS does.
	maxLinkHops = 40
	// maxLinkTextBytes is how much link text one resolution reads, the first link's included, as Linux's PATH_MAX
	// bounds a path. Padding such as "d/../" repeated cannot make a resolution cost more than this.
	maxLinkTextBytes = 4096
	// maxLinkTargetDepth is how many folders below the root one resolution may go down. An FS such as os.Root walks
	// the whole path on every call, so a chain far deeper than any repository holds would cost the square of its
	// depth; this bound, which max_depth does not change, keeps it linear (review rounds 3 and 4, R3-H2, R4-M1).
	maxLinkTargetDepth = 256
)

// linkTarget is where a symbolic link leads: a path inside the tree with no link in it and the type of what is there,
// a place outside the tree and how it leaves (absolute or above_root), or the reason it could not be resolved.
type linkTarget struct {
	real    string
	mode    fs.FileMode
	outside NoticeReason
	reason  NoticeReason
}

// pathFact is what the walk knows about a real path: its type, or the reason looking at it failed.
type pathFact struct {
	mode   fs.FileMode
	reason NoticeReason
}

// refusedAsTooLong reports a lookup of name that failed because no name can be that long: name has more than the 255
// bytes a Linux file system holds, and the FS gives none of the errors package fs names. It goes by the length because
// this package may not import the one that names the error, ENAMETOOLONG, nor read an error's text, which can hold a
// host path (consensus panel round 19, Q5).
func (f pathFact) refusedAsTooLong(name string) bool {
	return f.reason == ReasonOther && len(name) > maxNameCharacters
}

// resolve returns where the link at real leads, resolving it only the first time the run meets it.
func (w *walker) resolve(real string) (linkTarget, bool) {
	if target, found := w.resolved[real]; found {
		return target, true
	}
	target, ok := w.resolveLink(real)
	if ok {
		w.resolved[real] = target
	}
	return target, ok
}

// resolveLink resolves the link at real one segment at a time, as the kernel does: each segment is looked at without
// following it, and a link found along the way is replaced by its text before the next segment, so "sub/.." leaves
// the directory sub leads to, not the one sub sits in. Every path it looks at has no link above it, so even an FS
// that follows links anywhere, such as os.DirFS, is never asked about a path outside the tree. What it learns about a
// path is kept for the rest of the run, so no path is asked twice. It returns false when the walk must stop.
func (w *walker) resolveLink(real string) (linkTarget, bool) {
	r := linkResolution{w: w, at: rootNode, mode: fs.ModeDir, text: textCursor{read: 1}, budget: maxLinkTextBytes}
	if cut := lastSlash(real); cut >= 0 {
		r.at = w.paths.folder(real[:cut])
	}
	r.follow(real)
	memo := r.startDirPart()
	for !r.done {
		segment, more := r.next()
		if !more {
			return linkTarget{real: w.paths.nodes[r.at].path, mode: r.mode}, true
		}
		r.step(segment)
		memo = r.keptDirPart(memo)
	}
	return r.answer, !r.stopped
}

// linkResolution is the state of one resolveLink: the folder resolved so far, which holds no link, the type of what
// it names, the text being read and the texts it interrupted, how many links it has followed and how much link text
// it may still read. done marks an answer found before the end, and stopped one that ends the walk.
type linkResolution struct {
	w       *walker
	at      int32
	mode    fs.FileMode
	text    textCursor
	rest    []textCursor
	hops    int
	budget  int
	answer  linkTarget
	done    bool
	stopped bool
	// failed is the path at which a lookup or a link's text failed, and failedCode the notice a check that needs what
	// is there gives at it (review round 1, M1).
	failed     string
	failedCode NoticeCode
	// forImport marks an import check's lookup, which may decide a name that is not UTF-8 from a listing the walk
	// already made. The walk's own resolutions never do, so their answer does not depend on the order links are met
	// in (review round 3, R3-M2; review round 2, R2-M6; consensus panel Q14).
	forImport bool
	// followed lists the links a check's lookup followed.
	followed []string
	// nameTooLong is set when a check's lookup ended at a name the FS refused because of its length.
	nameTooLong bool
}

// finish ends the resolution with target.
func (r *linkResolution) finish(target linkTarget) {
	r.answer, r.done = target, true
}

// fail ends the resolution with reason, which a lookup of path met.
func (r *linkResolution) fail(reason NoticeReason, path string, code NoticeCode) {
	r.finish(linkTarget{reason: reason})
	r.failed, r.failedCode = path, code
}

// atEnd reports whether every segment has been read.
func (r *linkResolution) atEnd() bool {
	return r.text.read > len(r.text.text) && len(r.rest) == 0
}

// stop ends the resolution because the walk must stop.
func (r *linkResolution) stop() {
	r.done, r.stopped = true, true
}

// textCursor is a link text and how much of it was read: read past the end once its last segment was returned.
type textCursor struct {
	text string
	read int
}

// next returns the next segment of the text being read, splitting on "/" only, and goes back to the text it
// interrupted when that one is read to the end.
func (r *linkResolution) next() (string, bool) {
	for r.text.read > len(r.text.text) {
		if len(r.rest) == 0 {
			return "", false
		}
		r.text, r.rest = r.rest[len(r.rest)-1], r.rest[:len(r.rest)-1]
	}
	text, start := r.text.text, r.text.read
	end := start
	for end < len(text) && text[end] != '/' {
		end++
	}
	r.text.read = end + 1
	return text[start:end], true
}

// step resolves one segment. Any segment after one that names a file fails, "." and ".." included, as the kernel's
// ENOTDIR does.
func (r *linkResolution) step(segment string) {
	r.w.work++
	switch {
	case !r.mode.IsDir():
		r.finish(linkTarget{reason: ReasonNotExist})
	case segment == "" || segment == ".":
	case segment == "..":
		r.up()
	default:
		r.lookAt(segment)
	}
}

func (r *linkResolution) up() {
	if r.at == rootNode {
		r.finish(linkTarget{outside: ReasonAboveRoot})
		return
	}
	r.at, r.mode = r.w.paths.nodes[r.at].parent, fs.ModeDir
}
