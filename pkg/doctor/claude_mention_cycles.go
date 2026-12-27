package doctor

// mentionsInCycles looks for commands and skills below the links that the walk did not follow, because each leads to a
// folder that it lies in. Claude Code follows them (Claude Code 2.1.358).
type mentionsInCycles struct {
	*walker
	folders mentionFolders
	// done holds the real folders gone through, which hold the same files however many links lead there.
	done map[mentionFolder]bool
}

// noteMentionFilesInCycles notes the commands and skills below such links. Each has another path, where the walk saw it, and
// is noted once.
func (w *walker) noteMentionFilesInCycles(folders mentionFolders) {
	look := mentionsInCycles{walker: w, folders: folders, done: map[mentionFolder]bool{}}
	for _, notice := range w.notices {
		if notice.Code == NoticeSymlinkCycle && !look.noteBelow(notice.Path) {
			return
		}
	}
}

// noteBelow returns false when the run must stop.
func (m mentionsInCycles) noteBelow(link string) bool {
	for _, place := range m.folders.at(link) {
		if !m.noteIn(place) {
			return false
		}
	}
	return true
}

func (m mentionsInCycles) noteIn(place mentionFolder) bool {
	target, ok := m.resolveImportTarget(".", place.path)
	at := mentionFolder{path: target.real, kind: place.kind}
	if !ok || !target.mode.IsDir() || m.done[at] {
		return ok
	}
	m.done[at] = true
	files := m.filesThrough(place.path, target.real)
	for _, file := range m.folders.among(files) {
		if _, noted := m.mentions.firstPaths[file.real]; !noted && m.scope.coversReal(file.real) {
			m.mentions.firstPaths[file.real] = file.path
			m.mentions.inCycles = append(m.mentions.inCycles, file)
		}
	}
	return m.err == nil
}

// filesThrough returns the files below the folder real by the paths that they have through link, which leads to it.
func (w *walker) filesThrough(link, real string) []walkedFile {
	files := []walkedFile{}
	for _, file := range w.filesBelow(real) {
		if !w.tick() {
			break
		}
		files = append(files, walkedFile{path: joinRepoPath(link, below(file.path, real)), real: file.real})
	}
	return files
}

// readMentionsInCycles reads the files that only such a link makes a command or skill.
func (w *walker) readMentionsInCycles() {
	for _, file := range w.mentions.inCycles {
		text, ok := w.agentText(file.real)
		switch {
		case !ok || !w.tick():
			return
		case text.err != nil || text.tooLarge:
			w.checkAgentText(file, text)
		default:
			w.noteMentions(file, text.mentions)
		}
	}
}
