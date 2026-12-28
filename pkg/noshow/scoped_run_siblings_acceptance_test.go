package noshow_test

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A scoped run at a linked skill or command that mentions another (review round 2)", func() {
	DescribeTable("gives what a full run does", func(tree fstest.MapFS, severity noshow.Severity, paths ...string) {
		full := runOnce(noshow.Input{FS: tree})
		want := findingsOf(full, brokenMention)
		Expect(want).To(HaveLen(1))
		Expect(want[0].Severity).To(Equal(severity))

		for _, path := range paths {
			Expect(findingsOf(scopedTo(tree, path), brokenMention)).To(Equal(want), path)
		}
	},
		Entry("skills that are links to shared ones, by the shared folder's path or the link's", fstest.MapFS{
			".claude/skills/a": link("../../.agents/skills/a"), ".claude/skills/b": link("../../.agents/skills/b"),
			".agents/skills/a/SKILL.md": file("x\n"), ".agents/skills/b/SKILL.md": file("First follow @../a/SKILL.md\n"),
		}, noshow.SeverityMedium, ".agents/skills/b/SKILL.md", ".claude/skills/b/SKILL.md"),
		Entry("a folder of commands that is a link", fstest.MapFS{
			".claude/commands": link("../prompts"), "prompts/plan.md": file("x\n"), "prompts/b.md": file("Write the plan to @plan.md\n"),
		}, noshow.SeverityMedium, "prompts/b.md", ".claude/commands/b.md"),
		Entry("a real skill that names a linked one by the shared folder's path", fstest.MapFS{
			".claude/skills/a": link("../../.agents/skills/a"), ".agents/skills/a/SKILL.md": file("x\n"),
			".claude/skills/b/SKILL.md": file("First follow @../../../.agents/skills/a/SKILL.md\n"),
		}, noshow.SeverityMedium, ".claude/skills/b/SKILL.md"),
		Entry("a page beside a linked skill, which still blocks", fstest.MapFS{
			".claude/skills/b": link("../../.agents/skills/b"), ".agents/skills/b/SKILL.md": file("Read @ref.md\n"), ".agents/skills/b/ref.md": file("x\n"),
		}, noshow.SeverityHigh, ".agents/skills/b/SKILL.md", ".claude/skills/b/SKILL.md"),
	)
})

var _ = Describe("A scoped run in a repository with many links to rules (review round 2)", func() {
	manyLinks := func(links int) fstest.MapFS {
		tree := fstest.MapFS{"docs/a.md": file("@x.md\n")}
		for i := range links {
			tree[fmt.Sprintf(".claude/rules/l%d", i)] = link("../../shared")
		}
		for i := range 10 {
			tree[fmt.Sprintf("shared/r%d.md", i)] = file("x\n")
		}
		return tree
	}

	It("counts what the links lead to against max_link_copies, as a full run does", func() {
		in := noshow.Input{FS: manyLinks(10), Limits: noshow.Limits{MaxLinkCopies: 50}}
		full := runOnce(in)
		in.Paths = []string{"docs/a.md"}

		report := runOnce(in)

		Expect(full.Complete).To(BeFalse())
		Expect(report.Complete).To(BeFalse())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", noshow.NoticeLimitReached), HaveField("Detail.Limit", "max_link_copies"), HaveField("Detail.Value", int64(50)))))
	})

	It("takes no notice of the limit below it", func() {
		report := runOnce(noshow.Input{FS: manyLinks(4), Paths: []string{"docs/a.md"}, Limits: noshow.Limits{MaxLinkCopies: 50}})

		Expect(report.Complete).To(BeTrue())
	})

	It("lists each folder once, however many files are named", func() {
		tree, paths := manyLinks(3), []string{}
		for i := range 20 {
			path := fmt.Sprintf("docs/p%d.md", i)
			tree[path] = file("@gone.md\n")
			paths = append(paths, path)
		}
		recorded := &recordingFS{tree: tree}

		runOnce(noshow.Input{FS: recorded, Paths: paths})

		rules := 0
		for _, at := range recorded.accessed {
			if strings.HasPrefix(at, ".claude/rules/l0") {
				rules++
			}
		}
		Expect(rules).To(BeNumerically("<", 10))
	})
})
