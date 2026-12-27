package doctor

import (
	"io/fs"
	"strings"
	"unicode/utf8"
)

// ignoreFateOf reports whether an ignore rule matches target, a path in the tree where nothing is, or a folder
// above it, with the rules the walk applies: the .gitignore of each folder above it, the exclude content the caller
// gave, or the caller's matcher. A folder that is not there is matched as a folder, and target itself as a file and as
// a folder, since nothing says which it would be. It also reports it when a .gitignore on the way cannot be used, which
// its notice says, since a rule in it could match. A verdict the run's end cut short counts for nothing.
//
// A limit that stopped the walk does not stop this check, as it does not stop the others, so it runs as if the walk had
// not stopped.
func (w *walker) ignoreFateOf(target string) missingFate {
	stopped := w.stopped
	w.stopped = false
	defer func() { w.stopped = stopped || w.err != nil }()
	above := w.folderAbove(target)
	switch {
	case above.excused:
		return missingIgnored
	case above.unasked, !w.mayAskAbout(target):
		return missingUnexplained
	case w.ignore.mode == ignoreBuiltin:
		return w.ignore.builtin.fateOf(above.ignore, target, w.step)
	case w.ignored(above.ignore, target, false), w.ignored(above.ignore, target, true):
		return missingIgnored
	}
	return missingUnexplained
}

// ignoresFile reports whether git ignores the real path real, matched as a file, as git matches a link, whether or not
// something is there. A folder above it is matched as a folder. Like ignoreFateOf, it answers also when the walk stopped early.
func (w *walker) ignoresFile(real string) bool {
	stopped := w.stopped
	w.stopped = false
	defer func() { w.stopped = stopped || w.err != nil }()
	above := w.folderAbove(real)
	return above.excused || !above.unasked && w.mayAskAbout(real) && w.ignored(above.ignore, real, false)
}

// missingFolder is a folder above a missing path: where it is as written and, when it is there, where it is read, with
// the ignore frames that apply inside it.
type missingFolder struct {
	walkDir
	there bool
	// excused marks a folder below which every missing path is expected: an ignore rule matches it or one above it, or
	// one of their .gitignore files cannot be used.
	excused bool
	// unasked marks a folder with a name the caller's matcher is never asked about.
	unasked bool
}

// folderAbove returns the folder target is in. One that is there is worked out once, since many targets can share it.
func (w *walker) folderAbove(target string) missingFolder {
	path := folderOf(target)
	if folder, found := w.references.folders[path]; found {
		return folder
	}
	folder := w.readFolderAbove(path)
	if folder.there {
		w.references.folders[path] = folder
	}
	return folder
}

func (w *walker) readFolderAbove(path string) missingFolder {
	folder, isDir := missingFolder{walkDir: walkDir{path: ".", real: "."}, there: true}, true
	if path != "." {
		above := w.folderAbove(path)
		if above.excused || above.unasked || !w.mayAskAbout(path) {
			above.there, above.unasked = false, !above.excused
			return above
		}
		folder, isDir = w.folderBelow(above, path)
		folder.excused = !w.tick() || w.ignored(above.ignore, path, isDir)
	}
	if !folder.excused {
		frames, usable := w.framesOf(folder.walkDir, folder.there)
		folder.ignore, folder.excused = frames, !usable
	}
	return folder
}

// folderBelow returns the folder at path, which is in above, with the frames that apply to it, and whether an ignore
// rule matches it as a folder.
func (w *walker) folderBelow(above missingFolder, path string) (missingFolder, bool) {
	name := baseName(path)
	below, isDir := missingFolder{walkDir: walkDir{path: path, ignore: above.ignore}}, true
	if above.there && isFileName(name) && !hasTooLongName(name) {
		below.real, isDir, below.there = w.folderBehind(joinRepoPath(above.real, name))
	}
	return below, isDir
}

// mayAskAbout reports a path the run's matcher can be asked about: the caller's gets no name that no file can have.
func (w *walker) mayAskAbout(path string) bool {
	return w.ignore.mode != ignoreCaller || isFileName(baseName(path))
}

// isFileName reports a name a file can have: valid UTF-8, as fs.ValidPath asks, with no NUL byte.
func isFileName(name string) bool {
	return utf8.ValidString(name) && strings.IndexByte(name, 0) < 0
}

// folderBehind looks at real, a path above a missing target. It returns the real folder real leads to and whether there
// is one, and whether an ignore rule matches real as a folder: a link is matched as a file and followed, as in the walk,
// and nothing there as the folder it would be.
func (w *walker) folderBehind(real string) (folder string, isDir, there bool) {
	fact, ok := w.lookUp(real)
	switch {
	case !ok || fact.reason != "":
		return real, true, false
	case fact.mode&fs.ModeSymlink == 0:
		return real, fact.mode.IsDir(), fact.mode.IsDir()
	}
	link, ok := w.resolve(real)
	return link.real, false, ok && link.mode.IsDir()
}

// framesOf returns the ignore frames that apply inside dir: those of the folders above it and, when dir is there, its
// own .gitignore. It reports false when that file cannot be used, with the notice the walk gives for one.
func (w *walker) framesOf(dir walkDir, there bool) (ignoreFrames, bool) {
	if w.ignore.mode != ignoreBuiltin || !there {
		return dir.ignore, true
	}
	at := joinRepoPath(dir.real, ignoreFileName)
	fact, ok := w.lookUp(at)
	switch {
	case !ok:
		return nil, false
	case fact.reason == ReasonNotExist:
		return dir.ignore, true
	case fact.reason != "":
		w.noticeImportTarget(at, newNotice(NoticeUnreadableFile, at, reasonDetail(fact.reason)))
		return nil, false
	}
	file, ok := w.ignoreFileWithMode(at, fact.mode)
	if !ok {
		return nil, false
	}
	w.reportIgnoreFile(joinRepoPath(dir.path, ignoreFileName), file)
	return dir.ignore.withFile(dir.path, file), file.problem.Code == "" || file.problem.Code == NoticeIgnoreFileNotApplied
}
