package noshow

import (
	"io/fs"
	"slices"
)

// scopeEntry is what stands at a path in such a folder: real is where it is read, with a link at the path followed.
type scopeEntry struct {
	state   lookedState
	real    string
	mode    fs.FileMode
	ignored bool
	linked  bool
}

// entryIn looks at path, an entry of folder, as the walk does.
func (w *walker) entryIn(folder scopeFolder, path string) scopeEntry {
	name := baseName(path)
	entry := scopeEntry{real: joinRepoPath(folder.real, name), ignored: folder.ignored, linked: folder.linked}
	mode, ok := w.ancestorMode(folder.walkDir, name)
	if !ok {
		return scopeEntry{state: lookedNoticed}
	}
	if fact, ok := w.lookUp(entry.real); !ok || mode == fs.ModeIrregular && fact.reason == ReasonNotExist {
		entry.state = lookedMissing
		return entry
	}
	entry.mode = mode
	shape := shapeOfMode(mode)
	entry.ignored = entry.ignored || w.ignored(folder.ignore, path, shape == shapeFolder)
	switch {
	case w.stopped:
		entry.state = lookedNoticed
	case entry.ignored && !mayLoadByName(path, shape):
		entry.state = lookedIgnored
	case shape != shapeFile && w.skipped(folder.path, name):
		entry.state = lookedSkipped
	case shape == shapeLink:
		return w.behindScopeLink(folder, path, entry)
	default:
		entry.state = w.stateOf(path, entry)
	}
	return entry
}

// stateOf returns the state of an entry that is no link, or where one leads.
func (w *walker) stateOf(path string, entry scopeEntry) lookedState {
	switch {
	case entry.mode.IsDir():
		return lookedOpen
	case !entry.mode.IsRegular():
		w.specialFile(path, entry.mode)
		return lookedNoticed
	case entry.ignored && !isLoadedByFileName(path):
		return lookedIgnored
	}
	return lookedFile
}

// behindScopeLink follows the link at path.
func (w *walker) behindScopeLink(folder scopeFolder, path string, entry scopeEntry) scopeEntry {
	entry.state = lookedNoticed
	if w.links == nil {
		w.notice(NoticeSymlinkUnresolved, path, reasonDetail(ReasonNoLinkFacts))
		return entry
	}
	target, ok := w.resolve(entry.real)
	switch {
	case !ok || w.scope.lost[path].real != "":
	case target.outside != "":
		w.scope.lost[path] = lostLink{real: entry.real}
		w.outsideLink(path, target.outside)
	case target.reason != "":
		w.scope.lost[path] = lostLink{real: entry.real, isDead: isDangling(target.reason)}
		w.unresolvedLink(path, entry.real, target.reason)
	case target.mode.IsDir() && leadsBack(folder, target.real):
		w.recordCycle(entry.real, path)
		entry.state = lookedCycle
	default:
		entry.real, entry.mode = target.real, target.mode
		entry.linked = entry.linked || target.mode.IsDir()
		entry.state = w.stateOf(path, entry)
	}
	return entry
}

// leadsBack reports a link in folder to a folder that it lies in, as the walk, a copy of a linked folder or the search of an
// ignored one tells.
func leadsBack(folder scopeFolder, target string) bool {
	switch {
	case target == ".":
		return true
	case folder.ignored:
		return slices.Contains(folder.chain, target)
	case folder.copied != nil:
		return onCopyChain(folder.copied, target)
	}
	return onChain([]string{folder.real}, target)
}
