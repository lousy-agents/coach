package noshow

import (
	"slices"
	"strings"
)

// isAgentFile reports whether a built-in check applies to file: a catalog location claims it, it is an instruction
// outside the catalog's own locations, or a harness owns it (docs/noshow/spec.md, "Catalog matching"). A file a
// harness's suffix-restricted directory holds but does not load, such as .github/instructions/README.md, is not one.
func (s specData) isAgentFile(file string) bool {
	return s.claimable.mayClaim(file) && s.claimsAgentFile(file)
}

func (s specData) claimsAgentFile(file string) bool {
	if s.inLocation(file) || s.isNestedInstruction(file) || isNestedClaudeRule(file) || s.isNestedClaudeSkill(file) {
		return true
	}
	return s.claimedByIndicator(file) && !s.belowSuffixRestrictedDirectory(file)
}

func (s specData) inLocation(file string) bool {
	return slices.ContainsFunc(s.Catalog.Locations, func(location catalogLocation) bool {
		return locationClaims(location, file)
	})
}

func locationClaims(location catalogLocation, file string) bool {
	if file == location.Path {
		return true
	}
	return location.Match == matchDirectoryPrefix && isBelow(file, location.Path) &&
		strings.HasSuffix(file, location.FileSuffix)
}

// isNestedInstruction reports a name from nested_instruction_files in a subdirectory, which is an instruction there.
func (s specData) isNestedInstruction(file string) bool {
	slash := strings.LastIndex(file, "/")
	return slash >= 0 && slices.ContainsFunc(s.Catalog.NestedInstructionFiles, func(nested nestedInstructionFile) bool {
		return nested.Name == file[slash+1:]
	})
}

// isNestedClaudeRule reports a .md file below a subdirectory's own .claude/rules/.
func isNestedClaudeRule(file string) bool {
	segments := strings.Split(file, "/")
	for index := 1; index+2 < len(segments); index++ {
		if segments[index] == ".claude" && segments[index+1] == "rules" {
			return strings.HasSuffix(file, ".md")
		}
	}
	return false
}

// isNestedClaudeSkill reports the SKILL.md of a skill in a subdirectory's own .claude/skills/, which Claude Code offers once
// it works there (Claude Code 2.1.358).
func (s specData) isNestedClaudeSkill(file string) bool {
	folders, found := s.mentionFolders()
	return found && folders.isSkill(file)
}

func (s specData) claimedByIndicator(file string) bool {
	return slices.ContainsFunc(s.Harnesses, func(harness harnessFootprint) bool {
		return slices.ContainsFunc(harness.PrimaryIndicators, func(indicator string) bool {
			return file == indicator || (strings.HasSuffix(indicator, "/") && strings.HasPrefix(file, indicator))
		})
	})
}

func (s specData) belowSuffixRestrictedDirectory(file string) bool {
	return slices.ContainsFunc(s.Catalog.Locations, func(location catalogLocation) bool {
		return location.Match == matchDirectoryPrefix && location.FileSuffix != "" &&
			isBelow(file, location.Path)
	})
}

// isAgentPathOrAbove reports an agent file's path, or a directory at or above a catalog location's path or a
// harness's directory indicator, such as .claude, .github or .codex, or a subdirectory's own .claude or a folder in
// its .claude/rules: a link there that leads nowhere hides whatever a harness would load below it (consensus panel
// Q9). It matches as the catalog does, case-sensitively.
func (s specData) isAgentPathOrAbove(p string) bool {
	if s.isAgentFile(p) || holdsNestedClaudeRules(p) || s.holdsNestedClaudeSkills(p) {
		return true
	}
	above := func(path string) bool { return isBelow(path, p) }
	return slices.ContainsFunc(s.Catalog.Locations, func(location catalogLocation) bool { return above(location.Path) }) ||
		slices.ContainsFunc(s.Harnesses, func(harness harnessFootprint) bool {
			return slices.ContainsFunc(harness.PrimaryIndicators, above)
		})
}

// holdsNestedClaudeRules reports a subdirectory's .claude, its .claude/rules or a folder below that, where
// isNestedClaudeRule would claim a .md file.
func holdsNestedClaudeRules(dir string) bool {
	segments := strings.Split(dir, "/")
	last := len(segments) - 1
	if last >= 1 && segments[last] == ".claude" {
		return true
	}
	for index := 1; index < last; index++ {
		if segments[index] == ".claude" && segments[index+1] == "rules" {
			return true
		}
	}
	return false
}

// holdsNestedClaudeSkills reports a subdirectory's .claude/skills or a folder right in it.
func (s specData) holdsNestedClaudeSkills(dir string) bool {
	folders, found := s.mentionFolders()
	return found && (folders.isSkillsFolder(dir) || folders.isSkillsFolder(folderOf(dir)))
}

// isBelow reports whether path lies below the folder dir, without building dir+"/", which the copies through links ask
// often enough for the allocation to show (review round 2, R2-M10).
func isBelow(path, dir string) bool {
	return len(path) > len(dir) && path[len(dir)] == '/' && strings.HasPrefix(path, dir)
}
