package doctor_test

import (
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// loadedRepoTexts are lines that give findings, or not, by what else the repository holds.
var loadedRepoTexts = []string{
	"@gone.md", "@a.md", "@x.md", "@docs/a.md", "@docs/gone.md", `@docs\a.md`, `@a\b.md`, "@sub/a.md", "@CLAUDE.md", "@../a.md",
	"@.claude/commands/x.md", `@sub\a.md`, "[l](lost.md)", "[l](docs/lost.md)", "text",
	"See @a.md's rules", "See @docs/a.md[^1]", "@a.md+@gone.md", "@docs/a.md+@a.md", "@sub/a.md's", "(@docs/a.md)", "@a.md:12", "<rules>\n@docs/a.md\n</rules>",
	"- run ` @docs/a.md `", "- run <!-- @sub/a.md --> it", "@sub/CLAUDE.md", "@sub/AGENTS.md",
}

// randomLoadedRepo holds a random choice of the files that agents load by themselves, name to each other and stand in for
// each other with, links and ignore rules among them, the same for a seed.
func randomLoadedRepo(seed uint64) fstest.MapFS {
	random := rand.New(rand.NewPCG(seed, 1514))
	oneOf := func(all ...string) string { return all[random.IntN(len(all))] }
	linesOf := func(all ...string) *fstest.MapFile {
		lines := make([]string, 1+random.IntN(3))
		for i := range lines {
			lines[i] = oneOf(all...)
		}
		return file(strings.Join(lines, "\n") + "\n")
	}
	tree := fstest.MapFS{".gitignore": linesOf(loadedRepoIgnoreLines...)}
	for _, name := range []string{
		"CLAUDE.md", "AGENTS.md", "CLAUDE.local.md", "a.md", "x.md", "docs/a.md", "docs/AGENTS.md", "docs/CLAUDE.md", "sub/AGENTS.md",
		"sub/CLAUDE.md", "sub/a.md", "sub/a/b.md", "a/b.md", ".claude/CLAUDE.md", ".claude/AGENTS.md", ".claude/rules/r.md",
		".claude/rules/a.md", ".claude/commands/a.md", ".claude/commands/x.md", ".claude/commands/deep/x.md", ".claude/skills/s/SKILL.md",
		".claude/skills/s/x.md", "sub/.claude/CLAUDE.md", ".github/copilot-instructions.md", "zz.md",
	} {
		if random.IntN(5) < 2 {
			tree[name] = linesOf(loadedRepoTexts...)
		}
	}
	for _, name := range []string{"CLAUDE.md", "sub/CLAUDE.md", ".claude/skills/t", ".claude/rules/l.md", "sub/AGENTS.md", ".claude/commands/l.md"} {
		if tree[name] == nil && random.IntN(6) == 0 {
			tree[name] = link(strings.Repeat("../", strings.Count(name, "/")) + oneOf("gone.md", "docs/a.md", "docs", "a.md", "sub"))
		}
	}
	for _, name := range []string{"docs/.gitignore", "sub/.gitignore", ".claude/.gitignore"} {
		if random.IntN(4) == 0 {
			tree[name] = linesOf(loadedRepoIgnoreLines...)
		}
	}
	if random.IntN(3) == 0 {
		tree[".claude/settings.json"] = file(`{"claudeMdExcludes": ["` + oneOf("**/sub/**", "**/CLAUDE.md", "**/rules/**") + `"]}`)
	}
	if random.IntN(3) == 0 {
		addAgentLinks(tree, random)
	}
	if random.IntN(2) == 0 {
		addChainAndShorterWays(tree, random)
	}
	return withoutFileFolderClashes(tree)
}

// addAgentLinks adds links at names that agents look for, some to nothing, and links back up to a folder that they lie in, with
// a hook that uses one of them.
func addAgentLinks(tree fstest.MapFS, random *rand.Rand) {
	oneOf := func(all ...string) string { return all[random.IntN(len(all))] }
	const script = ".claude/hooks/guard.sh"
	if tree[".claude/settings.json"] == nil && random.IntN(3) > 0 {
		tree[".claude/settings.json"] = file(`{"hooks": {"PreToolUse": [{"hooks": [{"type": "command", "command": "` + oneOf("./"+script, "bash "+script, "other.sh") + `"}]}]}}`)
	}
	for _, at := range []struct{ name, one, other string }{
		{script, "gone.sh", "../../gone.md"}, {"agents.md", "gone.md", "a.md"}, {"AGENTS.MD", "gone.md", "x.md"}, {".claude/skills/u", "../..", "../../docs"},
		{".claude/rules/up", "../..", "../../sub"}, {"sub/up", "..", "../docs"}, {"docs/.claude", "..", "../sub"}, {".claude/skills/d/SKILL.md", "gone.md", "../../../gone.md"},
		{".github/skills", "../.claude/skills", "../gone"}, {".agents/skills/z", "../..", "gone"},
	} {
		if tree[at.name] == nil && random.IntN(3) == 0 {
			tree[at.name] = link(oneOf(at.one, at.other))
		}
	}
}

// addChainAndShorterWays lets one of the files that Claude Code loads by itself import n1.md, which imports n2.md, and so on past the
// last hop, and others name a file on the way.
func addChainAndShorterWays(tree fstest.MapFS, random *rand.Rand) {
	add := func(name, text string) {
		if entry := tree[name]; entry == nil {
			tree[name] = file(text)
		} else if entry.Mode&fs.ModeSymlink == 0 {
			tree[name] = file(string(entry.Data) + text)
		}
	}
	oneOf := func(all ...string) string { return all[random.IntN(len(all))] }
	const last = 7
	for n := 1; n < last; n++ {
		tree[fmt.Sprintf("n%d.md", n)] = file(fmt.Sprintf(oneOf("@n%d.md\n", "@n%d.md\n", "@n%d.md\n", "- run ` @n%d.md `\n"), n+1))
	}
	if random.IntN(3) > 0 {
		tree[fmt.Sprintf("n%d.md", last)] = file("text\n")
	}
	add(oneOf("CLAUDE.md", "AGENTS.md", "CLAUDE.local.md"), "@n1.md\n")
	for _, name := range []string{"CLAUDE.local.md", "a.md", "docs/a.md", "sub/AGENTS.md", "sub/CLAUDE.md", "zz/CLAUDE.md", "zz/deep/AGENTS.md"} {
		if random.IntN(3) == 0 {
			add(name, fmt.Sprintf("@%sn%d.md%s\n", strings.Repeat("../", strings.Count(name, "/")), 2+random.IntN(last-1), oneOf("", "", "'s", "+@a.md")))
		}
	}
}

var loadedRepoIgnoreLines = []string{"one", "two", "**/x/**/y", "gone.md", "x.md", "sub", "docs/", "CLAUDE.md", "!CLAUDE.md", "*.local.md", "commands"}

func sortedPaths(tree fstest.MapFS) []string { return slices.Sorted(maps.Keys(tree)) }

// realPathIn follows the links of tree on the way to name, the last one too where it leads to something.
func realPathIn(tree fstest.MapFS, name string) string {
	real, rest := "", strings.Split(name, "/")
	for len(rest) > 0 {
		real, rest = path.Join(real, rest[0]), rest[1:]
		if entry := tree[real]; entry != nil && entry.Mode&fs.ModeSymlink != 0 {
			if target := path.Join(path.Dir(real), string(entry.Data)); tree[target] != nil || len(rest) > 0 {
				real = target
			}
		}
	}
	return real
}
