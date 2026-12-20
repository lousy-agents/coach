package doctor_test

import (
	"context"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor.Run's links inside a copy whose search once disagreed with the copy (review round 5, R5-H2)", func() {
	When("a real subfolder comes back into the path under a new agent context", func() {
		DescribeTable("follows the link, as the copy enters a real subfolder whatever its path holds",
			func(tree fstest.MapFS, maxDepth int, want string) {
				report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: maxDepth}})

				Expect(report.Facts.AgentFiles).To(ContainElement(want))
			},
			Entry("rules linked one link deep, at max_depth 5", rulesBackTree(), 5, "docs/p/l/.claude/rules/x.md"),
			Entry("rules linked one link deep, at the default max_depth", rulesBackTree(), 0, "docs/p/l/.claude/rules/x.md"),
			Entry("a package's docs link to a rules folder whose .claude leads back up", fstest.MapFS{
				"lib/rules/x.md": {}, "lib/rules/.claude": link(".."),
				"pkg": link("node_modules/p"), "node_modules/p/docs": link("../../lib/rules"),
			}, 0, "pkg/docs/.claude/rules/x.md"),
		)
	})

	When("no depth is left at a real subfolder that is already on the path, with no agent file below (consensus panel Q18)", func() {
		It("does not follow the link, as a max_depth cut alone no longer makes a link worth following, and stays complete", func() {
			tree := fstest.MapFS{
				"node_modules/A/B/k": {}, "node_modules/A/B/up": link(".."),
				"node_modules/X/l": link("../A/B"), "docs/p": link("../node_modules/X"),
			}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 4}})

			Expect(limitNotices(report)).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("no depth is left at a link whose chain of links leads to an agent file", func() {
		chain := func() fstest.MapFS {
			return fstest.MapFS{"a/x": link("../t"), "t/b": link("../u"), "u/c": link("../v"), "v/AGENTS.md": {}}
		}

		It("follows it and reports the max_depth cut where the copy stops", func() {
			report := runListing(doctor.Input{FS: chain(), Limits: doctor.Limits{MaxDepth: 3}})

			Expect(limitNotices(report)).To(ContainElement(limitReached("a/x/b/c", "max_depth", 3)))
		})

		It("admits the agent file one level deeper", func() {
			report := runListing(doctor.Input{FS: chain(), Limits: doctor.Limits{MaxDepth: 4}})

			Expect(report.Facts.AgentFiles).To(ContainElement("a/x/b/c/AGENTS.md"))
		})
	})
})

var _ = Describe("doctor.Run's search behind a link whose only agent file lies behind a link to the root (review round 5, R5-L3)", func() {
	It("does not follow it, as the copy never enters a link to the root", func() {
		tree := fstest.MapFS{
			"AGENTS.md": {}, "s/f.txt": {}, "s/r": link(".."),
			"a": link("node_modules/p"), "node_modules/p/q": link("../../s"),
		}

		report := runListing(doctor.Input{FS: tree})

		Expect(report.Facts.Files).NotTo(ContainElement("a/q/f.txt"))
		Expect(report.Notices).To(ContainElement(cycle("s/r")))
	})
})

var _ = Describe("doctor.Run's search behind links that fan out and lead back to where it started (review round 5, R5-H1)", func() {
	DescribeTable("does work that grows with the tree",
		func(k int) {
			tree := fanBackTree(7, k)

			_, work, _ := runCost(newIndexedFS(tree))

			Expect(work).To(BeNumerically("<=", workPerEntry*treeSize(tree)))
		},
		Entry("4 links a level", 4),
		Entry("8 links a level", 8),
		Entry("16 links a level", 16),
		Entry("40 links a level", 40),
	)

	It("ends soon after the caller cancels, though it reads only listings it already has", func() {
		tree := kLinkFarm(2500, "SKILL.md")
		calls := &fsCalls{}
		runOnce(doctor.Input{FS: countingFS{fsys: tree, count: calls}, ListFiles: true})
		checks := &errCalls{after: 1 + calls.snapshot().calls}

		report, err := doctor.Run(checks.context(), doctor.Input{FS: tree, ListFiles: true})

		Expect(err).To(MatchError(context.Canceled))
		Expect(report.Notices[len(report.Notices)-1].Code).To(Equal(doctor.NoticeCancelled))
	})
})
