package doctor_test

import (
	"context"
	"io/fs"
	"maps"
	"math/rand/v2"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// randomIgnoreLines are the patterns a random linked tree's .gitignore files take, over the names its generator uses,
// so they ignore agent files, agent locations, links and plain folders, and re-include some.
var randomIgnoreLines = []string{
	"rules/", "AGENTS.md", "*.md", "docs", "l", "!x.md", ".claude", "skills/", "/a", "b", "!AGENTS.md", "m", "node_modules",
}

// withRandomIgnores adds, from seed, a .gitignore to about one folder in three of tree, the root included.
func withRandomIgnores(tree fstest.MapFS, seed uint64) fstest.MapFS {
	random := rand.New(rand.NewPCG(seed, seed+7))
	ref := newReferenceTree(tree)
	for _, dir := range slices.Sorted(maps.Keys(ref.dirs)) {
		if random.IntN(3) != 0 {
			continue
		}
		var lines string
		for range 1 + random.IntN(3) {
			lines += randomIgnoreLines[random.IntN(len(randomIgnoreLines))] + "\n"
		}
		if _, taken := tree[joinPath(dir, ".gitignore")]; !taken {
			tree[joinPath(dir, ".gitignore")] = gitignore(lines)
		}
	}
	return tree
}

// expectVerdictsMatchAncestors checks that every ignore verdict the walk and its copies reached, alias paths
// included, is the one ancestor-only loading gives for the same path (consensus panel round 8, Q19 point 6).
func expectVerdictsMatchAncestors(fsys fs.FS, ignore doctor.IgnoreInput) {
	_, verdicts, err := doctor.RunHearingIgnore(context.Background(), doctor.Input{FS: fsys, Ignore: ignore})
	Expect(err).NotTo(HaveOccurred())
	for _, v := range verdicts {
		Expect(doctor.AncestorIgnored(fsys, ignore, v.Path, v.IsDir)).To(Equal(v.Ignored), "%q (folder: %t)", v.Path, v.IsDir)
	}
}
