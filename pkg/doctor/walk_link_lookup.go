package doctor

import (
	"io/fs"
	"strings"
	"unicode/utf8"
)

// lookAt resolves one named segment below the resolved ones. A name that is not valid UTF-8 is refused before any
// cache or FS is asked, so its answer never depends on the order links are met in or on the FS (consensus panel Q14,
// review round 2, R2-M6). A resolution stops, as too_long, at a folder more than maxLinkTargetDepth below the root, so
// no path it asks an FS about is longer than that (review rounds 3 and 4, R3-H2, R4-M1).
func (r *linkResolution) lookAt(segment string) {
	node, named := r.w.paths.lastChild(r.at, segment)
	if !named {
		if !utf8.ValidString(segment) {
			r.finish(linkTarget{reason: ReasonNonUTF8Name})
			return
		}
		node = r.w.paths.child(r.at, segment)
	}
	fact, ok := r.w.nodeFact(node)
	switch {
	case !ok:
		r.stop()
	case fact.reason != "":
		r.finish(linkTarget{reason: fact.reason})
	case fact.mode&fs.ModeSymlink != 0:
		r.follow(r.w.paths.nodes[node].path)
	case fact.mode.IsDir() && r.w.paths.nodes[node].depth > maxLinkTargetDepth:
		r.finish(linkTarget{reason: ReasonTooLong})
	default:
		r.at, r.mode = node, fact.mode.Type()
	}
}

// lookUp returns what the walk knows about a real path, asking the FS with Lstat only the first time. A FileInfo the
// FS returns with no error and no value is invalid.
func (w *walker) lookUp(real string) (pathFact, bool) {
	if fact, found := w.known[real]; found {
		return fact, true
	}
	var fact pathFact
	if !w.fsCall(func() { fact = lstatFact(w.links, real) }) {
		return pathFact{}, false
	}
	w.known[real] = fact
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
	text, reason, ok := r.w.readLinkText(real)
	r.budget -= len(text)
	switch {
	case !ok:
		r.stop()
	case reason != "":
		r.finish(linkTarget{reason: reason})
	case r.budget < 0:
		r.finish(linkTarget{reason: ReasonTooLong})
	case strings.HasPrefix(text, "/"):
		r.finish(linkTarget{outside: ReasonAbsolute})
	default:
		r.rest, r.text = append(r.rest, r.text), textCursor{text: text}
	}
}

// readLinkText returns a link's text, reading it from the FS only the first time. Empty text is invalid.
func (w *walker) readLinkText(real string) (string, NoticeReason, bool) {
	if text, found := w.linkTexts[real]; found {
		return text, "", true
	}
	var text string
	var err error
	if !w.fsCall(func() { text, err = w.links.ReadLink(real) }) {
		return "", "", false
	}
	switch {
	case err != nil:
		return "", fileErrorReason(err), true
	case text == "":
		return "", ReasonInvalid, true
	}
	w.linkTexts[real] = text
	return text, "", true
}
