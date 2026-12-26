package doctor

import (
	"slices"
	"strings"
)

// mentionFolders are the folders that hold Claude Code's commands and skills. When one is used, Claude Code loads the files
// that it mentions with @. Commands are the Markdown files at any depth below Commands, at the root alone. Skills are the
// SKILL.md files right in a folder of a Skills folder, at the root or in any folder below it (Claude Code 2.1.358).
type mentionFolders struct {
	Commands string `json:"commands"`
	Skills   string `json:"skills"`
}

const skillFileName = "SKILL.md"

func (f mentionFolders) isCommand(path string) bool {
	return isBelow(path, f.Commands) && strings.HasSuffix(path, ".md")
}

func (f mentionFolders) isSkill(path string) bool {
	named, isSkillFile := strings.CutSuffix(path, "/"+skillFileName)
	return isSkillFile && f.isSkillsFolder(folderOf(named))
}

func (f mentionFolders) isSkillsFolder(folder string) bool {
	return folder == f.Skills || strings.HasSuffix(folder, "/"+f.Skills)
}

// isSkillCommand reports a SKILL.md in a folder of commands, in any case, which Claude Code takes for that folder's one
// command and reads as a skill.
func isSkillCommand(path string) bool { return strings.EqualFold(baseName(path), skillFileName) }

// mentionFolders returns the folders whose files' @ mentions a rule reads, if one does.
func (s specData) mentionFolders() (mentionFolders, bool) {
	at := slices.IndexFunc(s.Criteria, func(c criterion) bool { return c.args.brokenMention != nil })
	if at < 0 {
		return mentionFolders{}, false
	}
	return s.Criteria[at].args.brokenMention.mentionFolders, true
}

// among returns the commands and skills in files. A folder of commands that holds a SKILL.md has no other command.
func (f mentionFolders) among(files []walkedFile) []walkedFile {
	oneCommand := map[string]bool{}
	for _, file := range files {
		if f.isCommand(file.path) && isSkillCommand(file.path) {
			oneCommand[folderOf(file.path)] = true
		}
	}
	found := []walkedFile{}
	for _, file := range files {
		isCommand := f.isCommand(file.path) && (isSkillCommand(file.path) || !oneCommand[folderOf(file.path)])
		if isCommand || f.isSkill(file.path) {
			found = append(found, file)
		}
	}
	return found
}

// noteMentionFiles notes the first path of each real file behind the Claude Code commands and skills, before any is read:
// those among files, which come in path order, and then those below a link to a folder that the link lies in.
func (w *walker) noteMentionFiles(files []walkedFile) {
	w.mentions.firstPaths, w.mentions.paths = map[string]string{}, map[string]bool{}
	folders, found := w.spec.mentionFolders()
	if !found {
		return
	}
	for _, file := range folders.among(files) {
		w.mentions.paths[file.path] = true
		if _, noted := w.mentions.firstPaths[file.real]; !noted {
			w.mentions.firstPaths[file.real] = file.path
		}
	}
	w.noteMentionFilesInCycles(folders)
}
