package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"path"
	"testing/fstest"
)

// addImportChain adds pages that import each other in a row, longer than Claude Code follows, and one or two files that import
// a page of it, so that some are met too late to load what they import.
func addImportChain(random *rand.Rand, tree fstest.MapFS, holders []string) {
	const length = 6
	for i := range length {
		tree[fmt.Sprintf("docs/k%d.md", i)] = file(fmt.Sprintf("@k%d.md\n", i+1))
	}
	tree[fmt.Sprintf("docs/k%d.md", length)] = file(pickOne(random, []string{"", "@../gone.md\n"}))
	for range 1 + random.IntN(2) {
		at := pickOne(random, holders)
		page := fmt.Sprintf("docs/k%d.md", random.IntN(length))
		tree[at] = file("@" + relativeTo(path.Dir(at), page) + "\n" + string(tree[at].Data))
	}
}

// addKeptOutAgents adds an AGENTS.md that a CLAUDE.md stands in for and one below it that imports the same page, which
// Claude Code then takes for loaded.
func addKeptOutAgents(random *rand.Rand, tree fstest.MapFS) {
	tree["p/CLAUDE.md"], tree["p/AGENTS.md"], tree["p/z.md"] = file("x\n"), file("@z.md\n"), file(pickOne(random, []string{"", "@gone.md\n"}))
	tree["p/q/AGENTS.md"] = file("@../z.md\n")
}
