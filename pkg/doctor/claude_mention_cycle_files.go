package doctor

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
