package doctor_test

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// randomLimits picks, from seed, max_depth 1 to 4 or the default, and, for every other seed, max_entries and
// max_link_copies small enough to cut a random tree's walk or its copies.
func randomLimits(seed uint64) doctor.Limits {
	limits := doctor.Limits{MaxDepth: int(seed % 5)}
	if seed%2 == 1 {
		limits.MaxEntries = 6 + int(seed/2%40)
		limits.MaxLinkCopies = 1 + int(seed/3%30)
	}
	return limits
}

var _ = Describe("doctor.Run against a plain reference walker (review rounds 5 and 6, consensus panel Q18)", func() {
	DescribeTable("never misses an agent file, nor calls a run complete without one, on random trees with links",
		func(shape randomTreeShape, seeds uint64, broken bool) {
			overFollowed := 0
			for seed := range seeds {
				tree := randomLinkedTree(seed, shape)
				sound := plainSoundTree(tree)
				if broken {
					sound = brokenSoundTree(tree, seed)
				}

				By(fmt.Sprintf("seed %d", seed))
				if expectSound(sound, randomLimits(seed)) {
					overFollowed++
				}
				expectNoCanary(tree, canaryFailingFor(tree, seed), randomLimits(seed))
			}
			fmt.Fprintf(GinkgoWriter, "%d of %d runs gave cuts or cycles the reference does not\n", overFollowed, seeds)
		},
		Entry("600 small trees", smallRandomTree, uint64(600), false),
		Entry("600 larger trees with chains of links", largeRandomTree, uint64(600), false),
		Entry("600 larger trees where some folders cannot be listed or list a malformed name", largeRandomTree, uint64(600), true),
	)

	It("follows no link inside a copy and stays complete, on 300 random trees with nothing a copy could report", func() {
		for seed := range uint64(300) {
			By(fmt.Sprintf("seed %d", seed))
			expectNothingNested(randomLinkedTree(seed, plainRandomTree))
		}
	})

	It("gives the same report with shuffled listings and from disk through osfs, on 100 random trees", func() {
		for seed := range uint64(100) {
			By(fmt.Sprintf("seed %d", seed))
			expectSameReportEverywhere(randomLinkedTree(seed, largeRandomTree), seed, randomLimits(seed))
		}
	})

	DescribeTable("never misses an agent file on every tree the reviews reproduced a bug with",
		func(tree func() fstest.MapFS) {
			for _, maxDepth := range []int{1, 2, 3, 4, 5, 0} {
				_ = expectSound(plainSoundTree(tree()), doctor.Limits{MaxDepth: maxDepth})
				expectNoCanary(tree(), canaryFailingFor(tree(), uint64(maxDepth)), doctor.Limits{MaxDepth: maxDepth})
			}
		},
		Entry("R4-H1, searched alone", func() fstest.MapFS { return rulesLoopTree(false) }),
		Entry("R4-H1, after an earlier link", func() fstest.MapFS { return rulesLoopTree(true) }),
		Entry("R5-H2, rules back into the path", rulesBackTree),
		Entry("round 5, a folder leaned on leaves the path", laterFrameTree),
		Entry("R5-H2, a link chain at the depth limit", func() fstest.MapFS {
			return fstest.MapFS{"a/x": link("../t"), "t/b": link("../u"), "u/c": link("../v"), "v/AGENTS.md": {}}
		}),
		Entry("R5-H2, a subfolder on the path at the depth limit", func() fstest.MapFS {
			return fstest.MapFS{
				"node_modules/A/B/k": {}, "node_modules/A/B/up": link(".."),
				"node_modules/X/l": link("../A/B"), "docs/p": link("../node_modules/X"),
			}
		}),
		Entry("R5-H1, a fan with links back", func() fstest.MapFS { return fanBackTree(3, 2) }),
		Entry("R4-L3 and R3-M6, a cycle of three folders", func() fstest.MapFS {
			return fstest.MapFS{
				".claude/skills/s1": link("../../node_modules/R"),
				"node_modules/R/a1": link("../A"), "node_modules/R/m": link("../B"),
				"node_modules/A/b": link("../B"), "node_modules/A/z": link("../D"),
				"node_modules/B/c": link("../C"), "node_modules/C/a": link("../A"),
				"node_modules/D/SKILL.md": {},
			}
		}),
		Entry("R3-M2, a folder linked to itself", func() fstest.MapFS { return selfLinkedFolderTree(3) }),
		Entry("R3-H1, a chain deeper than max_depth", func() fstest.MapFS { return deepSearchTree(12) }),
		Entry("R2-H1, links into a cycle before an agent file", func() fstest.MapFS { return reorderedSearchTree(4, 3) }),
		Entry("R2-M10, a sibling farm", func() fstest.MapFS { return siblingLinkFarm(5) }),
		Entry("Q15, a skill farm", skillFarmTree),
		Entry("Q15, a farm of links to agent files", func() fstest.MapFS { return kLinkFarm(6, "SKILL.md") }),
		Entry("R6-M1, a stored yes reused with a folder back on the path", r6StoredYesTree),
		Entry("R6-M1, a search that does not know the copy's chain (review seed 5762)", func() fstest.MapFS {
			return fstest.MapFS{"b/m": link("node_modules"), "b/node_modules/m": link("../.github"), "b/.github/docs": link("..")}
		}),
	)
})

// r6StoredYesTree is review round 6's tree where the old search reused a "yes" found with fewer folders on its path
// and made a false max_depth cut at max_depth 2 (R6-M1).
func r6StoredYesTree() fstest.MapFS {
	return fstest.MapFS{
		"a/l": link("../node_modules/n"), "node_modules/n/.claude": link("."), "node_modules/n/rules": link("../f"),
		"node_modules/f/x.md": {}, "node_modules/f/.claude": link("../n"),
	}
}

var _ = Describe("doctor.Run makes no cut a copy that knows its chain would not, where the old search reused a stored yes (R6-M1, consensus panel Q18 rule 13)", func() {
	DescribeTable("gives only the cuts and cycles the reference gives",
		func(tree fstest.MapFS, limits doctor.Limits) {
			report := runListing(doctor.Input{FS: tree, Limits: limits})

			want := runReference(tree, appliedLimits(report), true)

			Expect(followLines(libraryResult(report).notices)).To(Equal(followLines(want.notices)))
		},
		Entry("random large tree 914", randomLinkedTree(914, largeRandomTree), randomLimits(914)),
		Entry("random large tree 2724", withoutLinksOutside(randomLinkedTree(2724, largeRandomTree)), randomLimits(2724)),
		Entry("random large tree 4124, a false max_depth cut on 6679964", withoutSkillFiles(withoutLinksOutside(randomLinkedTree(4124, largeRandomTree))), randomLimits(4124)),
	)
})

// withoutLinksOutside returns tree without its links out of the repository. One at an agent file's path makes a copy
// follow every link that leads to it, the ones that only close a cycle included, which the reference that knows the
// copy's chain does not follow (consensus panel Q18): another matter than the stored yes these trees reproduce.
func withoutLinksOutside(tree fstest.MapFS) fstest.MapFS {
	kept := fstest.MapFS{}
	links := newReferenceTree(tree)
	for name, f := range tree {
		if f.Mode&fs.ModeSymlink == 0 || links.target(name).outside == "" {
			kept[name] = f
		}
	}
	return kept
}

// withoutSkillFiles returns tree without its SKILL.md files. One that is a nested skill only at a path that goes through a
// folder twice makes a copy follow links that the reference does not, for the same reason.
func withoutSkillFiles(tree fstest.MapFS) fstest.MapFS {
	kept := maps.Clone(tree)
	maps.DeleteFunc(kept, func(name string, _ *fstest.MapFile) bool { return path.Base(name) == "SKILL.md" })
	return kept
}
