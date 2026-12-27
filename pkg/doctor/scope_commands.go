package doctor

import (
	"io/fs"
	"slices"
)

// withSkillCommands adds to files, for each command among them, the SKILL.md that would stand in for it: a folder of
// commands that holds one has no other command. It lists the folder, since the name counts in any case.
func (w *walker) withSkillCommands(files []walkedFile) []walkedFile {
	folders, found := w.spec.mentionFolders()
	listed := map[string]bool{}
	skills := []walkedFile{}
	for _, file := range files {
		folder := folderOf(file.path)
		if !found || !folders.isCommand(file.path) || isSkillCommand(file.path) || listed[folder] {
			continue
		}
		listed[folder] = true
		skills = append(skills, w.skillCommandsIn(folder, folders)...)
	}
	files = slices.Concat(files, skills)
	slices.SortFunc(files, compareWalked)
	return slices.Compact(files)
}

// isCommandOrSkill reports a file whose @ mentions Claude Code reads when it is used. It loads no other file for one, so a
// memory file has to import it before they are imports too.
func (w *walker) isCommandOrSkill(path string) bool { return w.mentions.paths[path] }

// isUnnamedCommand reports a command or skill that a scoped run was not asked about, where a full run would go through it: the
// file at path, which leads to real, or at a place where a link to real may be.
func (w *walker) isUnnamedCommand(path, real string) bool {
	if w.scope == nil {
		return false
	}
	return w.isCommandAt(path) || w.isCommandAt(real) || slices.ContainsFunc(w.linksTo(real), w.isCommandAt)
}

func (w *walker) isCommandAt(path string) bool {
	is, isKnown := w.scope.commands[path]
	if !isKnown {
		is = w.findCommandAt(path)
		w.scope.commands[path] = is
	}
	return is
}

func (w *walker) findCommandAt(path string) bool {
	folders, found := w.spec.mentionFolders()
	if !found || !fs.ValidPath(path) || !folders.isSkill(path) && !folders.isCommand(path) {
		return false
	}
	if entry := w.lookFor(path); entry.state != lookedFile || entry.ignored {
		return false
	}
	return folders.isSkill(path) || isSkillCommand(path) || len(w.skillCommandsIn(folderOf(path), folders)) == 0
}
