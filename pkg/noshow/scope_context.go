package noshow

// addContext admits the file at path, which the run reports nothing about.
func (w *walker) addContext(path string) {
	if w.scope.looked[path] {
		return
	}
	if entry := w.lookFor(path); entry.state == lookedFile {
		w.keepLooked(path, entry)
	}
}

// addFolderContext adds the Markdown files that folder holds, at any depth. What it reaches by a link to a folder counts
// against max_link_copies, as in a copy.
func (w *walker) addFolderContext(folder string) {
	if w.scope.listed[folder] {
		return
	}
	w.scope.listed[folder] = true
	at := w.folderFor(folder)
	if at.state != lookedOpen || w.stopped || w.linkLimitReached(at) {
		return
	}
	listing, ok := w.listDirectory(at.walkDir)
	if !ok {
		return
	}
	names := nameTally{}
	for _, entry := range listing {
		if !w.tick() || w.stopped {
			return
		}
		if !isFileName(entry.name) {
			names.entries = append(names.entries, entry)
			continue
		}
		w.addEntryContext(at, entry)
	}
	w.reportNames(at.walkDir, &names)
}

func (w *walker) addEntryContext(folder scopeFolder, entry listedEntry) {
	path := joinRepoPath(folder.path, entry.name)
	switch {
	case isMarkdownPath(path) && !entry.mode.IsDir():
		if !w.linkLimitReached(folder) {
			w.addContext(path)
		}
	case mayHoldFiles(entry.mode):
		w.addFolderContext(path)
	}
}

// linkLimitReached counts one more file or folder that the run reaches by way of folder, where a link led there.
func (w *walker) linkLimitReached(folder scopeFolder) bool {
	return folder.linked && w.cycleLimitReached(folder.path)
}
