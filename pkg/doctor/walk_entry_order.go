package doctor

import (
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"
)

// entryKind is what a directory entry is to a copy through a link, with any link resolved.
type entryKind int

const (
	entryFile entryKind = iota
	entrySubdir
	entryDirLink
	entrySpecial
	entryBadName
	entrySkippedLink
	entryOutside
	entryUnresolved
)

// orderedEntry is one entry of a real directory as a copy meets it. key orders entries so that a depth-first copy
// meets paths in byte order of the whole path: a directory sorts as its name followed by "/", so a-c comes before
// a/b, as in facts.files (DR-3).
type orderedEntry struct {
	name   string
	kind   entryKind
	mode   fs.FileMode
	target linkTarget
	key    string
	// link marks an entry that is a link, whatever it resolves to.
	link bool
}

// orderedEntries returns d's entries with every link resolved, in copy order, building them once per directory. It
// reports false when the walk must stop.
func (w *walker) orderedEntries(real string, d *realDir) ([]orderedEntry, bool) {
	if ordered, found := w.copies.ordered[real]; found {
		return ordered, true
	}
	ordered := make([]orderedEntry, 0, len(d.entries))
	for _, entry := range d.entries {
		e, ok := w.orderedEntry(joinRepoPath(real, entry.name), entry)
		if !ok {
			return nil, false
		}
		ordered = append(ordered, e)
	}
	slices.SortStableFunc(ordered, func(a, b orderedEntry) int { return strings.Compare(a.key, b.key) })
	w.copies.ordered[real] = ordered
	return ordered, true
}

func (w *walker) orderedEntry(real string, entry listedEntry) (orderedEntry, bool) {
	e := orderedEntry{name: entry.name, kind: entryKind(-1), mode: entry.mode, key: entry.name}
	switch mode := entry.mode; {
	case !utf8.ValidString(entry.name):
		e.kind = entryBadName
	case mode&fs.ModeSymlink != 0:
		return w.orderedLink(real, e)
	case mode.IsDir():
		e.kind, e.key = entrySubdir, entry.name+"/"
	case mode.IsRegular():
		e.kind, e.target = entryFile, linkTarget{real: real, mode: mode}
	default:
		e.kind = entrySpecial
	}
	return e, true
}

// orderedLink resolves a link for a copy. A link the spec skips by its name alone is never resolved, as in the walk.
func (w *walker) orderedLink(real string, e orderedEntry) (orderedEntry, bool) {
	e.link = true
	switch {
	case slices.Contains(w.spec.Skips.DirectoryNames, e.name):
		e.kind = entrySkippedLink
		return e, true
	case w.links == nil:
		e.kind, e.target = entryUnresolved, linkTarget{reason: ReasonNoLinkFacts}
		return e, true
	}
	target, ok := w.resolve(real)
	if !ok {
		return e, false
	}
	e.target, e.mode = target, target.mode
	switch {
	case target.outside != "":
		e.kind = entryOutside
	case target.reason != "":
		e.kind = entryUnresolved
	case target.mode.IsDir():
		e.kind, e.key = entryDirLink, e.name+"/"
	case target.mode.IsRegular():
		e.kind = entryFile
	default:
		e.kind = entrySpecial
	}
	return e, true
}
