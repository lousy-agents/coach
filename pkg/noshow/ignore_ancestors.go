package noshow

// ancestorFrames returns the frames that apply inside dir, adding its own .gitignore, without listing dir. It decides as the
// walk does at the same path (consensus panel round 8, Q19 points 1 and 6).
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
