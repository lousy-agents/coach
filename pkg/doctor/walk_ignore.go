package doctor

// ignoreMode is which matcher a run applies.
type ignoreMode int8

const (
	ignoreBuiltin ignoreMode = iota
	ignoreCaller
	ignoreOff
)

// ignoreState is how a run decides that a path is ignored, and what it read to decide.
type ignoreState struct {
	mode    ignoreMode
	builtin builtinIgnore
	caller  IgnoreMatcher
	// onVerdict, when a spec sets it, hears every verdict the walk and the copies reach, so the equivalence spec can
	// compare each with ancestor-only loading.
	onVerdict func(path string, isDir, ignored bool)
}

func newIgnoreState(in IgnoreInput, step func() bool, spend func(*ignoreSource, int) bool) ignoreState {
	switch {
	case in.Disable:
		return ignoreState{mode: ignoreOff}
	case in.Matcher != nil:
		return ignoreState{mode: ignoreCaller, caller: in.Matcher}
	}
	return ignoreState{builtin: newBuiltinIgnore(in, step, spend)}
}

// framesInside returns the ignore frames that apply to the entries of dir: those of the folders above it and, with the
// built-in matcher, its own .gitignore, rooted at dir.path, which for a copy through a link is the link's path
// (consensus panel round 8, Q19 point 1). It reports the .gitignore's notice, if it has one, the first time. It
// reports false when the walk must stop.
func (w *walker) framesInside(dir walkDir, d *realDir) (ignoreFrames, bool) {
	if w.ignore.mode != ignoreBuiltin {
		return nil, true
	}
	f, ok := w.folderIgnoreFile(dir.real, d)
	if !ok || !w.useIgnoreFile(joinRepoPath(dir.path, ignoreFileName), f) {
		return nil, false
	}
	return dir.ignore.withFile(dir.path, f), true
}

// withFile returns frames with f's patterns rooted at the folder at path, or frames itself when f applies nothing.
func (frames ignoreFrames) withFile(path string, f ignoreFile) ignoreFrames {
	base := path
	if base == "." {
		base = ""
	}
	return frames.withList(ignoreList{base: base, ignoreRules: f.rules})
}

// skipIgnored reports whether the entry of dir by that name is ignored, in which case the walk or a copy leaves it out.
// Where it is an agent file, or a folder or link at or above an agent location, it gets an ignored-agent-file notice,
// which leaves the run complete (consensus panel round 8, Q19 point 2); one that an agent loads by its name is read later
// all the same (lookAtIgnored). So does a folder or link below a directory-prefix location (review round 1, M1). Agent
// files inside any other ignored folder are not looked for. Once the run has stopped, every entry is skipped, so one
// whose decision the stop cut short is never admitted (review round 1, L1).
func (w *walker) skipIgnored(dir walkDir, name string, shape entryShape) bool {
	path := joinRepoPath(dir.path, name)
	if !w.ignored(dir.ignore, path, shape == shapeFolder) {
		return w.stopped
	}
	if w.spec.mayHoldAgentFiles(path, shape) {
		w.notice(NoticeIgnoredAgentFile, path, NoticeDetail{})
	}
	w.noteIgnored(dir, name, shape)
	return true
}

// ignored decides path with the run's matcher. A link is never a folder here, whatever it leads to, as git's lstat
// has it, so the caller passes isDir false for one.
func (w *walker) ignored(frames ignoreFrames, path string, isDir bool) bool {
	var verdict bool
	switch w.ignore.mode {
	case ignoreOff:
		return false
	case ignoreCaller:
		verdict = w.callerIgnored(path, isDir)
	default:
		verdict = w.ignore.builtin.ignored(frames, path, isDir)
		w.noteIgnoreSpent(folderOf(path))
	}
	if w.ignore.onVerdict != nil && !w.stopped {
		w.ignore.onVerdict(path, isDir, verdict)
	}
	return verdict && !w.stopped
}

// callerIgnored asks the caller's matcher. A matcher that panics, a bug in the caller's code, ends the run with
// ErrInvalidInput and a constant reason, as an FS that panics does; the panic value never reaches the error. It decides
// by whether the call returned, as fsCall does, because recover returns nil for panic(nil) under panicnil=1.
func (w *walker) callerIgnored(path string, isDir bool) bool {
	returned := false
	defer func() {
		if !returned {
			recover()
			w.end(errMatcherPanic)
		}
	}()
	verdict := w.ignore.caller.Ignored(path, isDir)
	returned = true
	return verdict
}
