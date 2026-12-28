package doctor

import (
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"
)

// lookAt resolves one named segment below the resolved ones. In the walk's own resolutions, a name that is not valid
// UTF-8 is refused before any cache or FS is asked, so its answer never depends on the order links are met in or on
// the FS (consensus panel Q14, review round 2, R2-M6); an import lookup may decide it from a listing the walk already
// made (refuseName). A resolution stops, as too_long, at a folder more than maxLinkTargetDepth below the root, so
// no path it asks an FS about is longer than that (review rounds 3 and 4, R3-H2, R4-M1).
func (r *linkResolution) lookAt(segment string) {
	node, numbered := r.numbered(segment)
	if !numbered {
		return
	}
	fact, ok := r.w.nodeFact(node)
	switch {
	case !ok:
		r.stop()
	case fact.reason != "":
		r.failLookup(fact, r.w.paths.nodes[node].path, segment)
	case fact.mode&fs.ModeSymlink != 0:
		r.follow(r.w.paths.nodes[node].path)
	case fact.mode.IsDir() && r.w.paths.nodes[node].depth > maxLinkTargetDepth:
		r.fail(ReasonTooLong, r.w.paths.nodes[node].path, NoticeUnreadableDirectory)
	default:
		r.at, r.mode = node, fact.mode.Type()
	}
}

// failLookup ends the resolution at path, whose last name is segment and which could not be looked at, as fact says.
func (r *linkResolution) failLookup(fact pathFact, path, segment string) {
	code := NoticeUnreadableDirectory
	if r.atEnd() {
		code = NoticeUnreadableFile
	}
	r.fail(fact.reason, path, code)
	r.nameTooLong = fact.refusedAsTooLong(segment)
}

// lookUp returns what the walk knows about a real path, asking the FS with Lstat only the first time, or, over an FS
// that cannot read symbolic links, the listing of its folder. It remembers a bounded number of paths with nothing there
// (missingMemory). A FileInfo the FS returns with no error and no value is invalid.
func (w *walker) lookUp(real string) (pathFact, bool) {
	if fact, found := w.knownFact(real); found {
		return fact, true
	}
	if w.links == nil {
		return w.listedFact(real)
	}
	var fact pathFact
	if !w.fsCall(func() { fact = lstatFact(w.links, real) }) {
		return pathFact{}, false
	}
	w.noteFact(real, fact)
	return fact, true
}

func lstatFact(links fs.ReadLinkFS, real string) pathFact {
	info, err := links.Lstat(real)
	switch {
	case err != nil:
		return pathFact{reason: fileErrorReason(err)}
	case info == nil:
		return pathFact{reason: ReasonInvalid}
	}
	return pathFact{mode: info.Mode().Type()}
}

// follow replaces the link at real with its text, which it reads literally, as fs.ReadLinkFS gives it: "/" is the
// only separator and only a leading "/" makes it absolute, so "\" and ":" are name characters, as they are to the
// kernel on Linux and macOS (DR-4, AC-5.2, consensus panel Q17). osfs turns Windows link text into this form.
func (r *linkResolution) follow(real string) {
	r.hops++
	if r.hops > maxLinkHops {
		r.finish(linkTarget{reason: ReasonLoop})
		return
	}
	if r.forImport {
		r.followed = append(r.followed, real)
	}
	text, reason, ok := r.w.readLinkText(real)
	r.budget -= len(text)
	switch {
	case !ok:
		r.stop()
	case reason != "":
		r.fail(reason, real, NoticeSymlinkUnresolved)
	case r.budget < 0:
		r.fail(ReasonTooLong, real, NoticeSymlinkUnresolved)
	case strings.HasPrefix(text, "/"):
		r.finish(linkTarget{outside: ReasonAbsolute})
	default:
		r.rest, r.text = append(r.rest, r.text), textCursor{text: text}
	}
}

// refuseName ends a resolution at a segment that is not valid UTF-8, which fs.FS cannot open. For an import check, in a
// folder the walk listed whole with no such name, nothing by it is there, so it is missing; anywhere else, and always
// for the walk's own resolutions, the run cannot tell, so it fails at the folder (review rounds 2 and 3, R2-L4, R3-M2).
func (r *linkResolution) refuseName() {
	dir := r.w.paths.nodes[r.at].path
	if listing, found := r.w.dirs[dir]; r.forImport && found && listing.err == nil && !listing.malformed &&
		!slices.ContainsFunc(listing.entries, func(entry listedEntry) bool { return !utf8.ValidString(entry.name) }) {
		r.finish(linkTarget{reason: ReasonNotExist})
		return
	}
	r.fail(ReasonNonUTF8Name, dir, NoticeUnreadableDirectory)
}
