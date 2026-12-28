package doctor

// aheadRulesBytes is how large a .gitignore a reader compiles. The walk compiles a larger one itself, and offers what is
// below it.
const aheadRulesBytes = 64 << 10

// ignoreRead is what reading a .gitignore gave. A reader leaves it for the walk, so the file is read once, and the walk
// compiles it, counts it and reports on it in its own order.
type ignoreRead struct {
	content []byte
	err     error
	// panicked says that the FS panicked, or ended the goroutine.
	panicked bool
}

// readIgnore reads the .gitignore of dir, whose listing is l, and returns the rules for what is below. One that is a link
// or a folder, that cannot be read or is too large applies nothing. It reports false when it leaves this to the walk.
func (a *readAhead) readIgnore(dir walkDir, l *aheadListing) (ignoreFrames, bool) {
	mode, found := listedMode(&realDir{entries: l.entries}, ignoreFileName)
	if !found || !mode.IsRegular() || a.ignore.mode == ignoreOff {
		return dir.ignore, true
	}
	if !a.mayReadIgnore() {
		return nil, false
	}
	real := joinRepoPath(dir.real, ignoreFileName)
	l.ignoreFile = &ignoreRead{panicked: true}
	content, err := readAtMost(a.fsys, real, a.limits.MaxFileBytes, a.isLive)
	*l.ignoreFile = ignoreRead{content: content, err: err}
	a.countIgnoreBytes(len(content))
	switch size := int64(len(content)); {
	case size > a.limits.MaxFileBytes:
		return dir.ignore, true
	case size > aheadRulesBytes:
		return nil, false
	}
	return dir.ignore.withFile(dir.path, ignoreFile{rules: parseIgnoreFile(real, content, a.isLive)}), true
}

// mayReadIgnore reports that the readers have not yet read as much as max_ignore_bytes. Each can go past it by one file.
func (a *readAhead) mayReadIgnore() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ignoreBytes < a.limits.MaxIgnoreBytes
}

func (a *readAhead) countIgnoreBytes(read int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ignoreBytes += int64(read)
}

func (a *readAhead) isLive() bool { return a.ctx.Err() == nil }

// ignoreContent returns what the .gitignore at real holds, from the reader that read it, if one did. A panic of the FS in
// the reader happens here again, for fsCall to end the run as for any other.
func (w *walker) ignoreContent(real string) ([]byte, error) {
	folder := w.dirs[folderOf(real)]
	if folder == nil || folder.ignoreFile == nil {
		return readAtMost(w.fsys, real, w.limits.MaxFileBytes, w.contextLive)
	}
	read := *folder.ignoreFile
	folder.ignoreFile = nil
	if read.panicked {
		panic(errFSPanicked)
	}
	return read.content, read.err
}
