package noshow_test

import (
	"math/rand/v2"
	"path"
	"strings"
	"testing/fstest"
)

// randomScopeTree returns a small repository of files that agents load, files those name, ignore files, settings and, where
// links are asked for, links among them.
func randomScopeTree(random *rand.Rand, links bool) fstest.MapFS {
	folders := []string{"", "", "", "p/", "p/q/", "docs/"}
	names := []string{
		"CLAUDE.md", "CLAUDE.md", "CLAUDE.local.md", ".claude/CLAUDE.md", "AGENTS.md", "AGENTS.md", "AGENTS.override.md", ".claude/AGENTS.md",
		".claude/rules/a.md", ".claude/rules/b.md", ".claude/commands/c.md", ".claude/commands/d/SKILL.md", ".claude/commands/d/e.md",
		".claude/skills/s/SKILL.md", ".claude/skills/s/x.md", ".claude/agents/g.md", ".github/copilot-instructions.md",
		".github/instructions/i.instructions.md", ".github/instructions/j.instructions.md", "x.md", "y.md", "z.md", "x.md", "y.md",
	}
	tree := fstest.MapFS{}
	paths := []string{}
	for range 3 + random.IntN(9) {
		at := pickOne(random, folders) + pickOne(random, names)
		if _, taken := tree[at]; !taken {
			tree[at] = file("")
			paths = append(paths, at)
		}
	}
	for _, at := range paths {
		tree[at] = file(randomInstructions(random, path.Dir(at), paths))
	}
	if random.IntN(4) == 0 {
		addImportChain(random, tree, paths)
	}
	if random.IntN(8) == 0 {
		addKeptOutAgents(random, tree)
	}
	if random.IntN(3) == 0 {
		tree[pickOne(random, folders)+".gitignore"] = gitignore(pickOne(random, []string{"x.md\n", "docs/\n", "CLAUDE.local.md\n", "*.md\n!CLAUDE.md\n", "gone.md\n", ".claude/\n"}))
	}
	if random.IntN(5) == 0 {
		tree[".claude/settings.json"] = file(pickOne(random, []string{`{"claudeMdExcludes": ["**/p/**"]}`, `{"claudeMdExcludes": ["**/CLAUDE.md"]}`, `{"claudeMdExcludes": ["**/rules/*"]}`, `{`, `{}`}))
	}
	if random.IntN(8) == 0 {
		tree[".gitmodules"] = file("[submodule \"m\"]\n\tpath = " + pickOne(random, []string{"docs", "m", "p"}) + "\n\turl = u\n")
	}
	for range random.IntN(3) {
		at := pickOne(random, folders) + pickOne(random, append(names, "docs", "p", "x"))
		if links && !isTaken(tree, at) {
			tree[at] = link(relativeTo(path.Dir(at), pickOne(random, append(paths, "p", "docs", ".", "gone.md", "gone.md", "m/x.md"))))
		}
	}
	return tree
}

func pickOne[T any](random *rand.Rand, from []T) T { return from[random.IntN(len(from))] }

// isTaken reports a path that tree holds a file at, or a file below.
func isTaken(tree fstest.MapFS, name string) bool {
	for at := range tree {
		if at == name || strings.HasPrefix(at, name+"/") {
			return true
		}
	}
	return false
}
