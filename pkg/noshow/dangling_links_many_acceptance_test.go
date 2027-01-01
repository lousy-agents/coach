package noshow_test

import (
	"context"
	"fmt"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Many links to nothing behind many links (recheck of PR 1492; #1392)", func() {
	work := func(tree fstest.MapFS, copies int) int {
		_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: copies}})
		Expect(err).NotTo(HaveOccurred())
		return steps
	}

	It("counts each look at one, also where the rule has no place, up to max_link_copies of them (H1)", func() {
		few, many := deadSkillFarm(200, 10), deadSkillFarm(200, 60)

		Expect(work(many, 100_000) - work(few, 100_000)).To(BeNumerically(">=", 2*50*200))
		Expect(work(many, 300) - work(few, 300)).To(BeNumerically("<", 2_000))
	})

	It("counts them also where the folder holds a file after them", func() {
		few, many := deadSkillFarm(200, 10), deadSkillFarm(200, 60)
		few["t/z.md"], many["t/z.md"] = file(""), file("")

		Expect(work(many, 100_000) - work(few, 100_000)).To(BeNumerically(">=", 2*50*200))
	})

	It("ends soon after the caller's deadline (H1)", func() {
		tree := deadSkillFarm(2_000, 500)

		took := runTime(time.Second, func() {
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			_, _ = noshow.Run(ctx, noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 10_000_000}})
		})

		Expect(took).To(BeNumerically("<", time.Second))
	})

	It("leaves the run incomplete when it left paths out and none of the others blocks", func() {
		tree := withInstructions(nil)
		for i := range 5 {
			tree[fmt.Sprintf("t/rules/r%d", i)] = link("gone")
		}
		for i := range 40 {
			tree[fmt.Sprintf("p%02d/.claude", i)] = link("../t")
		}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 90}})

		Expect(report.Findings).To(HaveLen(5))
		Expect(report.IncompleteCauses).To(Equal([]noshow.IncompleteCause{{Code: noshow.NoticeSymlinkUnresolved, Count: 5}}))
	})

	It("stays complete when each blocks, also at a path that was left out (L23)", func() {
		tree := withInstructions(fstest.MapFS{"web/.claude": link("../zz/.claude"), "zz/.claude/rules/z.md": link("gone.md")})
		for i := range 20 {
			tree[fmt.Sprintf("t/rules/r%d.md", i)] = link("gone.md")
		}
		for i := range 5 {
			tree[fmt.Sprintf("a%d/.claude", i)] = link("../t")
		}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 40}})

		Expect(report.Findings).To(HaveLen(21))
		Expect(report.Findings).To(HaveEach(HaveField("Blocking", true)))
		Expect(report.Complete).To(BeTrue())
	})

	It("says how many paths it left out past max_link_copies (L19)", func() {
		tree := withInstructions(nil)
		for i := range 5 {
			tree[fmt.Sprintf("t/rules/r%d.md", i)] = link("gone.md")
		}
		for i := range 40 {
			tree[fmt.Sprintf("p%02d/.claude", i)] = link("../t")
		}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 90, MaxRelatedLocations: 100}})

		Expect(report.Findings).To(HaveLen(5))
		for _, finding := range report.Findings {
			Expect(len(finding.RelatedLocations) + finding.RelatedLocationsLeftOut).To(Equal(39))
		}
		Expect(report.Findings[0].RelatedLocationsLeftOut).To(BeNumerically(">", 0))
	})
})

// deadSkillFarm returns a folder of dead links that folders links lead to, at paths that no place takes in.
func deadSkillFarm(dead, folders int) fstest.MapFS {
	tree := withInstructions(nil)
	for i := range dead {
		tree[fmt.Sprintf("t/r%d.md", i)] = link("gone.md")
	}
	for i := range folders {
		tree[fmt.Sprintf(".agents/skills/l%d", i)] = link("../../t")
	}
	return tree
}
