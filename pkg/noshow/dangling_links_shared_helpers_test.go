package noshow_test

import (
	"maps"
	"math/rand/v2"
	"path"
	"regexp"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// withInstructions returns more with a CLAUDE.md and an AGENTS.md at the root.
func withInstructions(more fstest.MapFS) fstest.MapFS {
	tree := fstest.MapFS{"CLAUDE.md": file("Text.\n"), "AGENTS.md": file("Text.\n")}
	maps.Copy(tree, more)
	return tree
}

// blockingPlaces are the places below which randomSharedFolders puts links to nothing, and where one blocks.
var blockingPlaces = regexp.MustCompile(`^(.*/)?(CLAUDE\.md|AGENTS\.md|\.claude/rules/(.*/)?[^/]*\.md|\.claude/skills/[^/]*/SKILL\.md)$` +
	`|^\.github/hooks/(.*/)?[^/]*\.json$|\.claude/skills/[^/.]+$`)

// blockingSkills are those where one blocks unless a folder above, up to the folder of skills, holds a SKILL.md.
var blockingSkills = regexp.MustCompile(`^\.(github|agents|claude)/skills/(.*/)?(SKILL\.md|[^/.]+)$`)

// randomSharedFolders returns folders that hold links to nothing and links to those folders where agents look, none of them
// back up to a folder it lies in, which randomRoundTree makes, and which paths its claudeMdExcludes names.
func randomSharedFolders(random *rand.Rand) (tree fstest.MapFS, isExcluded func(string) bool) {
	folders := []string{"s", "s/pdf", "s/office/pdf", "s/rules", "t", "t/pdf"}
	names := []string{"SKILL.md", "SKILL.md", "a.md", "x.json", "CLAUDE.md", "AGENTS.md", "notes"}
	places := []string{".claude/rules/team", ".claude/rules/hooks", ".claude/skills", ".claude/skills/office", ".github/hooks", ".github/skills", ".agents/skills", "web/.claude/skills", "web/.claude", "api/.claude", "web/.claude/rules", "s/t", "docs/t"}
	tree = fstest.MapFS{"README.md": file("")}
	for _, folder := range folders {
		tree[folder+"/keep.txt"] = file("")
		tree[folder+"/"+names[random.IntN(len(names))]] = link("gone")
		tree[folder+"/"+names[random.IntN(len(names))]] = link("gone")
		if random.IntN(3) == 0 {
			tree[folder+"/SKILL.md"] = file("Text.\n")
		}
	}
	for range 1 + random.IntN(4) {
		at, target := places[random.IntN(len(places))], folders[random.IntN(len(folders))]
		if isBackUp := strings.HasPrefix(at, target+"/"); !isBackUp {
			linkFolder(tree, at, target)
		}
	}
	if random.IntN(2) == 0 {
		return tree, func(string) bool { return false }
	}
	tree[sharedSettings] = excludingSettings("**/web/**")
	return tree, isLoadedByClaudeInWeb
}

func isLoadedByClaudeInWeb(at string) bool {
	return strings.HasPrefix(at, "web/") && path.Base(at) != "AGENTS.md" && (path.Base(at) == "CLAUDE.md" || strings.Contains(at, ".claude/rules/"))
}

// linkFolder makes at a link to the folder target, unless something is there or a file or link is above it.
func linkFolder(tree fstest.MapFS, at, target string) {
	for name := range tree {
		if name == at || strings.HasPrefix(name, at+"/") || strings.HasPrefix(at, name+"/") {
			return
		}
	}
	tree[at] = link(strings.Repeat("../", strings.Count(at, "/")) + target)
}

// deadLinksThatBlock returns, by the plain rule, the links to nothing that have a path at a place that blocks and that is
// not excluded, with one finding for each.
func deadLinksThatBlock(tree fstest.MapFS, isExcluded func(string) bool) map[string]int {
	blocking := map[string]int{}
	for at, real := range everyDeadPath(tree) {
		isSkill := blockingSkills.MatchString(at) && !(&roundTree{MapFS: tree}).isBelowSkill(folderOfLink(at))
		if (blockingPlaces.MatchString(at) || isSkill) && !isExcluded(at) {
			blocking[real] = 1
		}
	}
	return blocking
}

// blockedDeadLinks returns how many blocking findings report has for each link, by its own path.
func blockedDeadLinks(report noshow.Report, paths map[string]string) map[string]int {
	blocked := map[string]int{}
	for _, finding := range report.Findings {
		if finding.RuleID == danglingAgentLink && finding.Blocking {
			blocked[paths[finding.Path]]++
		}
	}
	return blocked
}

// folderOfLink returns the folder whose place a link at the path at takes: its own, for a SKILL.md, and otherwise at.
func folderOfLink(at string) string { return strings.TrimSuffix(at, "/SKILL.md") }
