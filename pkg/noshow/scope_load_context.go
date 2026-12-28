package noshow

// addLoadContext admits the files that Claude Code goes through before the file at path in the same session, or that stand
// in for it.
func (w *walker) addLoadContext(path string) {
	if isClaudeMemoryFile(path) {
		w.addMemoryContext(path)
		return
	}
	folder, isAgents := agentsFolder(path)
	if !isAgents {
		folder = folderOf(path)
	}
	w.addSessionMemory(folder)
}

// addSessionMemory admits every file that a session loads by itself in folder and the folders above it.
func (w *walker) addSessionMemory(folder string) {
	for _, above := range foldersDownTo(folder) {
		w.addFolderMemory(above, true)
		w.addContext(joinRepoPath(above, agentsName))
		w.addContext(joinRepoPath(above, ".claude/"+agentsName))
	}
}

// foldersDownTo returns the root and each folder on the way to folder, itself last.
func foldersDownTo(folder string) []string {
	folders := []string{"."}
	for at := range len(folder) {
		if folder[at] == '/' {
			folders = append(folders, folder[:at])
		}
	}
	if folder != "." {
		folders = append(folders, folder)
	}
	return folders
}
