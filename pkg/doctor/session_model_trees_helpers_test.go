package doctor_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing/fstest"
)

func (m sessionModel) tree() fstest.MapFS {
	tree := fstest.MapFS{}
	for name, targets := range m.files {
		text := "Text.\n"
		for _, target := range targets {
			text += "@" + strings.Repeat("../", strings.Count(name, "/")) + "./" + target + "\n"
		}
		if m.isBlank(name) {
			text = "\n"
		}
		tree[name] = file(text)
	}
	return tree
}

// randomSessionModel returns a model of some of 48 files. The first six are plain documents, most of which import the next.
func randomSessionModel(random *rand.Rand) sessionModel {
	model := sessionModel{files: map[string][]string{}, loaded: map[string]bool{}}
	names := []string{"d0.md", "d1.md", "d2.md", "d3.md", "d4.md", "d5.md", "a/CLAUDE.md", "a/b/CLAUDE.md", "a/b/AGENTS.md", "a/b/c/AGENTS.md"}
	for _, folder := range []string{"a", "a", "a/b", "a/b/c", "q"} {
		names = append(names, inFolder(folder, "CLAUDE.md", "AGENTS.md", "AGENTS.md", ".claude/CLAUDE.md", ".claude/AGENTS.md", "CLAUDE.local.md", ".claude/rules/r.md")...)
	}
	names = append(names, "AGENTS.md", ".claude/rules/r.md", "CLAUDE.md")
	for i, name := range names {
		if isLeftOut := i >= 6 && random.IntN(5) < 3 || name == "CLAUDE.md" && random.IntN(4) > 0; !isLeftOut {
			model.files[name] = randomTargets(random, names, i)
		}
	}
	return model
}

// randomTargets returns what the file at names[i] imports, or its own name for an empty one.
func randomTargets(random *rand.Rand, names []string, i int) []string {
	name, targets := names[i], []string{}
	for range random.IntN(3) {
		targets = append(targets, names[[]int{random.IntN(6), random.IntN(len(names))}[random.IntN(2)]])
	}
	if i < 5 && random.IntN(3) > 0 {
		targets = append(targets, names[i+1])
	}
	if random.IntN(8) == 0 || name == "CLAUDE.md" && random.IntN(3) > 0 {
		return []string{name}
	}
	return slices.DeleteFunc(slices.Compact(targets), func(target string) bool { return target == name })
}
