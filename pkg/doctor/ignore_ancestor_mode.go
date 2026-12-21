package doctor

import "io/fs"

// ancestorMode returns the type of dir's entry name, without following a link, as the walk's listing gives it. A name
// that does not exist has no type bits set but ModeIrregular, so it is never read as a file or a folder. Where the FS
// can tell links apart it looks the entry up alone; where it cannot, it lists dir, as the walk does, since fs.Stat
// would follow a link the walk refuses to follow (review round 1, M3). A lookup or listing that fails gets the notice
// the walk would give, and reports false as its second result, so the verdict is not known.
func (w *walker) ancestorMode(dir walkDir, name string) (fs.FileMode, bool) {
	if w.links != nil {
		return w.ancestorLookUp(dir, name)
	}
	d, ok := w.lookDir(dir.real)
	if !ok {
		return 0, false
	}
	if d.err != nil {
		w.unreadableDirectory(dir.path, d.err)
		return 0, false
	}
	if mode, found := listedMode(d, name); found {
		return mode, true
	}
	return fs.ModeIrregular, true
}

// ancestorLookUp looks dir's entry name up without listing dir. One that does not exist is no entry; any other failure
// gets the notice the walk would give when it reached that entry: unreadable-file for a .gitignore, unreadable-directory
// for a folder.
func (w *walker) ancestorLookUp(dir walkDir, name string) (fs.FileMode, bool) {
	fact, ok := w.lookUp(joinRepoPath(dir.real, name))
	switch {
	case !ok:
		return 0, false
	case fact.reason == "":
		return fact.mode, true
	case fact.reason == ReasonNotExist:
		return fs.ModeIrregular, true
	case name == ignoreFileName:
		w.notice(NoticeUnreadableFile, joinRepoPath(dir.path, name), reasonDetail(fact.reason))
	default:
		w.notice(NoticeUnreadableDirectory, joinRepoPath(dir.path, name), reasonDetail(fact.reason))
	}
	return 0, false
}
