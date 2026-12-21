package doctor

import (
	"io/fs"
	"strings"
)

// ancestorIgnored is the walker's form of ancestorIgnored. It reports false as its second result when the walk must
// stop, or when a folder above path is not one the walk could enter.
func (w *walker) ancestorIgnored(path string, isDir bool) (bool, bool) {
	dir := walkDir{path: ".", real: "."}
	frames, ok := w.ancestorFrames(dir)
	segments := strings.Split(path, "/")
	for _, name := range segments[:len(segments)-1] {
		if !ok {
			return false, false
		}
		var ignored bool
		dir, ignored, ok = w.ancestorStep(dir, frames, name)
		if ignored {
			return true, true
		}
		if ok {
			frames, ok = w.ancestorFrames(walkDir{path: dir.path, real: dir.real, ignore: frames})
		}
	}
	return ok && w.ignored(frames, path, isDir), ok
}

// ancestorStep goes down from dir into its entry name: it reports the folder reached, whether name is ignored there,
// and false when name is not a folder or a link to one the walk could follow.
func (w *walker) ancestorStep(dir walkDir, frames ignoreFrames, name string) (walkDir, bool, bool) {
	next := walkDir{path: joinRepoPath(dir.path, name), real: joinRepoPath(dir.real, name)}
	mode, ok := w.ancestorMode(dir, name)
	if !ok || w.ignored(frames, next.path, mode.IsDir()) {
		return next, ok && !w.stopped, false
	}
	if mode&fs.ModeSymlink == 0 {
		return next, false, mode.IsDir()
	}
	target, ok := w.resolve(next.real)
	if !ok || target.outside != "" || target.reason != "" || !target.mode.IsDir() {
		return next, false, false
	}
	next.real = target.real
	return next, false, true
}

// ancestorFrames returns the frames that apply inside dir, adding its own .gitignore.
func (w *walker) ancestorFrames(dir walkDir) (ignoreFrames, bool) {
	if w.ignore.mode != ignoreBuiltin {
		return nil, true
	}
	mode, ok := w.ancestorMode(dir, ignoreFileName)
	if !ok {
		return nil, false
	}
	f, ok := w.ignoreFileWithMode(joinRepoPath(dir.real, ignoreFileName), mode)
	if !ok || !w.useIgnoreFile(joinRepoPath(dir.path, ignoreFileName), f) {
		return nil, false
	}
	return dir.ignore.withFile(dir.path, f), true
}
