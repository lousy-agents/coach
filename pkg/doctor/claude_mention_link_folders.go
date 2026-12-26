package doctor

import "strings"

// mentionFolder is a folder in which Claude Code looks for commands or skills, and what for.
type mentionFolder struct {
	path string
	kind mentionFolderKind
}

type mentionFolderKind int8

const (
	holdsCommands mentionFolderKind = iota
	holdsSkills
	isOneSkill
)

// at returns the folders at or below link, itself one of them or a .claude folder, in which Claude Code looks for commands
// or skills.
func (f mentionFolders) at(link string) []mentionFolder {
	above := folderOf(f.Commands)
	switch {
	case link == above:
		return []mentionFolder{{f.Commands, holdsCommands}, {f.Skills, holdsSkills}}
	case strings.HasSuffix(link, "/"+above):
		return []mentionFolder{{joinRepoPath(link, baseName(f.Skills)), holdsSkills}}
	case link == f.Commands, isBelow(link, f.Commands):
		return []mentionFolder{{link, holdsCommands}}
	case f.isSkillsFolder(link):
		return []mentionFolder{{link, holdsSkills}}
	case f.isSkillsFolder(folderOf(link)):
		return []mentionFolder{{link, isOneSkill}}
	}
	return nil
}
