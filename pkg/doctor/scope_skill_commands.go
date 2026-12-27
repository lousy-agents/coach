package doctor

// skillCommandsIn returns the SKILL.md files in a folder of commands that the walk admits.
func (w *walker) skillCommandsIn(folder string, folders mentionFolders) []walkedFile {
	found, isKnown := w.scope.skillCommands[folder]
	if !isKnown {
		found = w.findSkillCommandsIn(folder, folders)
		w.scope.skillCommands[folder] = found
	}
	return found
}

func (w *walker) findSkillCommandsIn(folder string, folders mentionFolders) []walkedFile {
	found := []walkedFile{}
	at := w.folderFor(folder)
	if at.state != lookedOpen {
		return found
	}
	listing, ok := w.listDirectory(at.walkDir)
	if !ok {
		return found
	}
	for _, entry := range listing {
		path := joinRepoPath(folder, entry.name)
		if !isSkillCommand(path) || !folders.isCommand(path) {
			continue
		}
		if skill := w.lookFor(path); skill.state == lookedFile && !skill.ignored {
			found = append(found, walkedFile{path: path, real: skill.real})
		}
	}
	return found
}
