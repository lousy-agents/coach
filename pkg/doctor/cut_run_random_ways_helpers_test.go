package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing/fstest"
)

// randomImportWays holds a chain of imports in pkg about as long as Claude Code follows, with shorter ways into it, imports in the
// code of list items, a missing file at some of the ends, and AGENTS.md files that others may keep from loading, the same for a seed.
func randomImportWays(seed uint64) fstest.MapFS {
	const last = 6
	random := rand.New(rand.NewPCG(seed, 5))
	tree := fstest.MapFS{}
	add := func(name, target string) {
		up := strings.Repeat("../", strings.Count(strings.TrimPrefix(name, "pkg/"), "/"))
		line := []string{"@%s\n", "@%s\n", "- run ` @%s `\n", "- run <!-- @%s --> it\n"}[random.IntN(4)]
		if target == "gone.md" {
			line = "@%s\n"
		}
		held := ""
		if tree[name] != nil {
			held = string(tree[name].Data)
		}
		tree[name] = file(held + fmt.Sprintf(line, up+target))
	}
	onChain := func() string { return fmt.Sprintf("n%d.md", 1+random.IntN(last)) }
	add("pkg/CLAUDE.md", "n1.md")
	for n := 1; n < last; n++ {
		add(fmt.Sprintf("pkg/n%d.md", n), fmt.Sprintf("n%d.md", n+1))
	}
	add(fmt.Sprintf("pkg/n%d.md", last), "gone.md")
	for _, name := range []string{"pkg/CLAUDE.md", "pkg/CLAUDE.local.md", "pkg/AGENTS.md", "pkg/api/AGENTS.md"} {
		if random.IntN(3) == 0 {
			add(name, onChain())
		}
	}
	for _, target := range []string{"api/CLAUDE.md", "api/AGENTS.md"} {
		if random.IntN(2) == 0 {
			add("pkg/"+target, []string{"gone.md", onChain()}[random.IntN(2)])
			add([]string{"pkg/AGENTS.md", "pkg/" + onChain(), "pkg/" + onChain()}[random.IntN(3)], target)
		}
	}
	return tree
}
