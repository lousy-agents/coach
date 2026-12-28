package noshow

import (
	"slices"
	"strings"
)

// linkPlaceAt returns the place of the rule that finds a link that leads to nothing at path.
func (w *walker) linkPlaceAt(path string) (linkPlace, bool) {
	for _, place := range w.spec.linkPlaces() {
		if takesIn(place.Pattern, path) && w.holds(place, path) {
			return place, true
		}
	}
	return linkPlace{}, false
}

// holds reports whether what place asks of the tree is so at path.
func (w *walker) holds(place linkPlace, path string) bool {
	switch place.When {
	case whenNotBelowSkill:
		skills, _, _ := strings.Cut(place.Pattern, "/*")
		return !w.isInSkill(folderOf(folderIn(path)), skills)
	case whenUsedByHook:
		return w.hooks.use(path, w.tick)
	case whenNoOtherAgentsMD:
		return !w.hasAgentsMD(folderOf(path))
	}
	return true
}

// agentsMDSpellings are the usual ways to write AGENTS.md. Copilot CLI reads it in any letters, and passes over a link to nothing
// and a folder of that name. One that is empty or leads out of the repository it takes, and then reads no other (1.0.129).
var agentsMDSpellings = []string{"AGENTS.md", "AGENTS.MD", "agents.md", "Agents.md"}

// hasAgentsMD reports whether folder holds an AGENTS.md, in any of its spellings, that leads to something other than a folder,
// or may, whether or not git ignores it. Where the run stops before it knows, it may.
func (w *walker) hasAgentsMD(folder string) bool {
	return slices.ContainsFunc(agentsMDSpellings, func(name string) bool {
		target, _ := w.resolveImportTarget(".", "./"+folder+"/"+name)
		return target.status != EdgeMissingTarget && target.status != EdgeNotRegular
	})
}

// folderIn returns the folder whose place a link at path takes: its own, for a SKILL.md, and otherwise path itself.
func folderIn(path string) string {
	if baseName(path) == skillFileName {
		return folderOf(path)
	}
	return path
}

// isInSkill reports whether folder, at or below the folder skills, or one above it down from there, holds a SKILL.md.
// Copilot and Pi look for no other skill below such a folder, whatever the SKILL.md says and whether or not git ignores it.
// Codex does, but loads no SKILL.md that is a link (Copilot CLI 1.0.129, Pi 0.73.1, Codex 0.180.0).
func (w *walker) isInSkill(folder, skills string) bool {
	if folder != skills && !isBelow(folder, skills) || !w.tick() {
		return false
	}
	known, asked := w.inSkill[folder]
	if !asked {
		target, ok := w.resolveImportTarget(".", "./"+folder+"/"+skillFileName)
		known = ok && target.status == EdgeOK || w.isInSkill(folderOf(folder), skills)
		w.inSkill[folder] = known
	}
	return known
}
