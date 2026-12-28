package noshow_test

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What a scoped run finds, in many small repositories (AC-11.3 as amended in consensus panel round 28)", func() {
	It("is what a full run finds at those paths, but where a scope-undecided notice says otherwise", func() {
		random := rand.New(rand.NewPCG(1375, 11))
		met := map[string]int{}
		for range 1500 {
			tree := randomScopeTree(random, false)
			full := runOnce(noshow.Input{FS: tree})
			paths := filesOf(tree)
			for _, path := range paths {
				expectScopedAsFull(tree, full, []string{path})
			}
			expectScopedAsFull(tree, full, []string{pickOne(random, paths), pickOne(random, paths), pickOne(random, paths)})
			for _, finding := range full.Findings {
				met[finding.RuleID]++
			}
		}
		Expect(slices.Sorted(maps.Keys(met))).To(ContainElements(slices.DeleteFunc(rulesOnFiles(), func(id string) bool { return id == danglingLink })), "each built-in rule on files finds something in one of these repositories")
	})

	It("is the same beside links, at the paths that no link leads to", func() {
		random := rand.New(rand.NewPCG(1375, 12))
		dead := 0
		for range 1500 {
			tree := randomScopeTree(random, true)
			full := runOnce(noshow.Input{FS: tree})
			paths := pathsNoLinkChanges(tree)
			for _, path := range paths {
				expectScopedAsFull(tree, full, []string{path})
			}
			dead += deadLinksFound(tree, full, paths)
		}
		Expect(dead).To(BeNumerically(">", 100), "findings at links that lead to nothing")
	})
})

// rulesOnFiles returns the built-in rules but for the ones on whole repositories.
func rulesOnFiles() []string {
	return slices.DeleteFunc(builtinRuleIDs(), func(id string) bool { return slices.Contains(presenceRules, id) })
}

var _ = Describe("The files that a scoped run takes for agent files, through links and ignore rules (DR-21)", func() {
	It("are those that a full run does, on 400 random trees", func() {
		for seed := range uint64(400) {
			tree := withRandomIgnores(randomLinkedTree(seed, largeRandomTree), seed)
			full, verdicts, err := noshow.RunHearingIgnore(GinkgoT().Context(), noshow.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())
			for _, verdict := range slices.DeleteFunc(verdicts, func(verdict noshow.IgnoreVerdict) bool { return verdict.IsDir }) {
				found := slices.Contains(scopedTo(tree, verdict.Path).Facts.AgentFiles, verdict.Path)
				Expect(found).To(Equal(slices.Contains(full.Facts.AgentFiles, verdict.Path)), "seed %d, %q", seed, verdict.Path)
			}
		}
	})
})
