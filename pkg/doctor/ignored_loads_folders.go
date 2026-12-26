package doctor

import (
	"slices"
	"unicode/utf8"
)

// lookBelowIgnored looks for the files an agent loads in the real folder that the entry is, or leads to.
func (w *walker) lookBelowIgnored(entry ignoredEntry, real string, linked bool) {
	if w.tooDeep(entry.in.dir, entry.path) {
		return
	}
	folder := ignoredFolder{
		dir:    walkDir{path: entry.path, real: real, depth: entry.in.dir.depth + 1},
		chain:  append(slices.Clip(entry.in.chain), real),
		linked: linked,
	}
	listing, ok := w.lookDir(real)
	switch {
	case !ok:
		return
	case listing.err != nil:
		w.unreadableDirectory(entry.path, listing.err)
	case listing.malformed:
		w.notice(NoticeUnreadableDirectory, entry.path, reasonDetail(ReasonInvalid))
	}
	w.lookThroughIgnored(folder, listing.entries)
}

// lookThroughIgnored looks at those of a folder's entries that an agent may load. A name that is not UTF-8 among them
// leaves it undecided what the agent loads there.
func (w *walker) lookThroughIgnored(folder ignoredFolder, entries []listedEntry) {
	badNames := false
	for _, listed := range entries {
		entry := folder.entry(listed.name, listed.mode)
		if !w.step() {
			return
		}
		if !mayLoadByName(entry.path, shapeOfMode(listed.mode)) {
			continue
		}
		if !utf8.ValidString(listed.name) {
			badNames = true
			continue
		}
		if w.ignoredLimitReached(folder) {
			return
		}
		w.lookAtIgnoredEntry(entry)
	}
	if badNames {
		w.notice(NoticeUnreadableDirectory, folder.dir.path, reasonDetail(ReasonNonUTF8Name))
	}
}

// ignoredLimitReached counts one more entry, as the walk counts one it lists and a copy one it reaches.
func (w *walker) ignoredLimitReached(folder ignoredFolder) bool {
	if folder.linked {
		return w.copyLimitReached(folder.dir.path)
	}
	return w.entryLimitReached(folder.dir.path)
}
