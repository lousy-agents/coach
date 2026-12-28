package noshow

// addMemoryContext admits the memory files that Claude Code goes through before the one at path. A session loads the rules
// and CLAUDE.local.md of the root last, and the files of a folder below after those of the folders on the way there.
func (w *walker) addMemoryContext(path string) {
	folder, isRule := memoryFolder(path)
	switch {
	case folder != ".":
		for _, above := range foldersDownTo(folder)[1:] {
			w.addFolderMemory(above, above != folder || isRule)
		}
	case isRule || baseName(path) == "CLAUDE.local.md":
		w.addFolderMemory(folder, true)
	}
}

// memoryFolder returns the folder that the memory file at path is for.
func memoryFolder(path string) (folder string, isRule bool) {
	if folder, isRule = rulesHolder(path); isRule {
		return folder, true
	}
	if folder = folderOf(path); baseName(folder) == ".claude" {
		folder = folderOf(folder)
	}
	return folder, false
}

func (w *walker) addFolderMemory(folder string, withRules bool) {
	w.addMemoryNames(folder)
	if withRules {
		w.addFolderContext(joinRepoPath(folder, ".claude/rules"))
	}
}

func (w *walker) addMemoryNames(folder string) {
	for _, name := range claudeMemoryNames {
		w.addContext(joinRepoPath(folder, name))
	}
}
