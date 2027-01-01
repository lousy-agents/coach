package noshow_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The files that Claude Code takes for commands and skills, whose @ mentions noshow checks (Claude Code 2.1.358; review of coach PR 1481, H2, M2, M3 and M6)", func() {
	const missing = "Read @docs/gone.md first.\n"
	pathsIn := func(tree fstest.MapFS) []string {
		tree["CLAUDE.md"] = file("Text.\n")
		report := runOnce(noshow.Input{FS: tree})
		Expect(report.Complete).To(BeTrue())
		found := []string{}
		for _, each := range findingsOf(report, brokenMention) {
			found = append(found, each.Path)
		}
		return found
	}

	DescribeTable("are",
		func(path string) {
			Expect(pathsIn(fstest.MapFS{path: file(missing)})).To(Equal([]string{path}))
		},
		Entry("a command", ".claude/commands/x.md"),
		Entry("a command in folders", ".claude/commands/a/b/x.md"),
		Entry("a skill", ".claude/skills/pdf/SKILL.md"),
		Entry("a skill in a subfolder of the repository", "pkg/.claude/skills/pdf/SKILL.md"),
		Entry("a skill in a folder far below", "a/b/c/.claude/skills/pdf/SKILL.md"),
		Entry("the SKILL.md of a folder of commands", ".claude/commands/a/SKILL.md"),
	)

	DescribeTable("are not",
		func(path string) { Expect(pathsIn(fstest.MapFS{path: file(missing)})).To(BeEmpty()) },
		Entry("a SKILL.md among the files of a skill", ".claude/skills/writer/examples/pdf/SKILL.md"),
		Entry("a SKILL.md in a group of skills", ".claude/skills/group/pdf/SKILL.md"),
		Entry("a SKILL.md in no folder of its own", ".claude/skills/SKILL.md"),
		Entry("another file of a skill", ".claude/skills/pdf/forms.md"),
		Entry("a name in lower case", ".claude/skills/pdf/skill.md"),
		Entry("a command in a subfolder of the repository", "pkg/.claude/commands/x.md"),
		Entry("a file of another kind among the commands", ".claude/commands/x.txt"),
		Entry("a skill of another agent", ".agents/skills/pdf/SKILL.md"),
	)

	It("are only the SKILL.md in a folder of commands that has one, and those in the folders below", func() {
		tree := fstest.MapFS{".claude/commands/a/SKILL.md": file("Text.\n"), ".claude/commands/a/x.md": file(missing), ".claude/commands/a/b/y.md": file(missing)}

		Expect(pathsIn(tree)).To(Equal([]string{".claude/commands/a/b/y.md"}))
	})

	It("take a name in lower case for such a SKILL.md in a folder of commands, though not in one of skills", func() {
		tree := fstest.MapFS{".claude/commands/a/skill.md": file("@${CLAUDE_SKILL_DIR}/x.md @docs/none.md\n"), ".claude/commands/a/x.md": file(missing)}

		Expect(pathsIn(tree)).To(Equal([]string{".claude/commands/a/skill.md"}))
	})

	It("reads a mention in a subfolder's skill from the root, and says so where the file is in that subfolder", func() {
		tree := fstest.MapFS{"docs/x.md": file(""), "pkg/docs/y.md": file(""), "pkg/.claude/skills/s/SKILL.md": file("@docs/x.md\n@docs/y.md\n@${CLAUDE_SKILL_DIR}/z.md\n"), "pkg/.claude/skills/s/z.md": file("")}

		Expect(subjectsOf(runOnce(noshow.Input{FS: tree}), brokenMention)).To(Equal([]string{"docs/y.md"}))
	})

	DescribeTable("are found behind a link that leads back up, which Claude Code follows",
		func(tree fstest.MapFS, want ...string) { Expect(pathsIn(tree)).To(Equal(want)) },
		Entry("a skill that is the repository", fstest.MapFS{".claude/skills/s": link("../.."), "SKILL.md": file(missing)}, ".claude/skills/s/SKILL.md"),
		Entry("a folder of commands", fstest.MapFS{".claude/commands": link("."), ".claude/x.md": file(missing)}, ".claude/commands/x.md"),
		Entry("a folder in the commands", fstest.MapFS{".claude/commands/all": link("../.."), "docs/x.md": file(missing)}, ".claude/commands/all/docs/x.md"),
		Entry("a folder of skills", fstest.MapFS{".claude/skills": link(".."), "pdf/SKILL.md": file(missing), "a/pdf/SKILL.md": file(missing)}, ".claude/skills/pdf/SKILL.md"),
		Entry("the .claude folder", fstest.MapFS{".claude": link("."), "skills/pdf/SKILL.md": file(missing), "commands/x.md": file(missing)}, ".claude/commands/x.md", ".claude/skills/pdf/SKILL.md"),
		Entry("a subfolder's .claude folder", fstest.MapFS{"pkg/.claude": link("."), "pkg/skills/pdf/SKILL.md": file(missing), "pkg/commands/x.md": file(missing)}, "pkg/.claude/skills/pdf/SKILL.md"),
		Entry("one that a second link leads to", fstest.MapFS{".claude/skills/s": link("../.."), ".claude/skills/t": link("../.."), "SKILL.md": file(missing)}, ".claude/skills/s/SKILL.md"),
	)

	It("are given at their own path where only the file itself is a link, and such a link leads to it too", func() {
		tree := fstest.MapFS{".claude/skills/a": link("../.."), ".claude/skills/t/SKILL.md": link("../../../SKILL.md"), "SKILL.md": file(missing)}

		Expect(pathsIn(tree)).To(Equal([]string{".claude/skills/t/SKILL.md"}))
	})

	It("takes no other file for a command behind such a link than elsewhere", func() {
		tree := fstest.MapFS{".claude/commands": link("."), ".claude/pdf/SKILL.md": file("Text.\n"), ".claude/pdf/forms.md": file(missing), ".claude/x.txt": file(missing)}

		Expect(pathsIn(tree)).To(BeEmpty())
	})

	It("finds a file beside a skill that such a link leads to", func() {
		tree := fstest.MapFS{"tools/.claude/skills/s": link("../.."), "tools/SKILL.md": file("@forms.md @${CLAUDE_SKILL_DIR}/forms.md\n"), "tools/forms.md": file("")}

		found := findingsOf(runOnce(noshow.Input{FS: tree}), brokenMention)

		Expect(found).To(ConsistOf(HaveField("Blocking", true)))
	})

	It("says so when it cannot read one of them", func() {
		tree := fstest.MapFS{".claude/skills/s": link("../.."), "SKILL.md": file("Text that is too long.\n")}

		Expect(runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFileBytes: 4}}).Complete).To(BeFalse())
	})

	It("gives no more notices of files outside the repository than max_findings_per_rule, and counts the rest", func() {
		tree := fstest.MapFS{".claude/commands/x.md": file("@~/a.md @~/b.md\n"), ".claude/commands/y.md": file("@~/c.md @docs/gone.md @docs/none.md\n")}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 1}})

		Expect(report.Notices).To(HaveLen(2))
		Expect(report.Notices).To(ContainElement(notice(noshow.NoticeLimitReached, ".", true, noshow.NoticeDetail{Limit: "max_findings_per_rule", Value: 1, RuleID: brokenMention, Count: 3})))
	})

	It("keeps the first findings and notices in path order, and counts all the rest, over many commands", func() {
		tree := fstest.MapFS{"docs/x.md": file("")}
		for i := range 90 {
			tree[fmt.Sprintf(".claude/commands/c%02d.md", i)] = file(strings.Repeat("@/docs/x.md @/docs/gone.md @docs/gone.md ` @/docs/x.md `\n", 60))
		}
		whereIn := func(report noshow.Report) []string {
			places := []string{}
			for _, each := range findingsOf(report, brokenMention) {
				places = append(places, fmt.Sprintf("%s:%02d %s", each.Path, each.Range.StartLine, each.Severity))
			}
			slices.Sort(places)
			return places
		}

		all := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 11_000}})
		cut := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 130}})

		Expect(whereIn(all)).To(HaveLen(90 * 120))
		Expect(whereIn(all)[121]).To(Equal(".claude/commands/c01.md:01 medium"))
		Expect(all.Notices).To(HaveLen(90 * 60))
		Expect(whereIn(cut)).To(Equal(whereIn(all)[:130]))
		Expect(cut.Notices).To(HaveLen(131))
		Expect(cut.Notices).To(ContainElement(notice(noshow.NoticeLimitReached, ".", true, noshow.NoticeDetail{Limit: "max_findings_per_rule", Value: 130, RuleID: brokenMention, Count: 90*180 - 260})))
	})

	rulesFolderThatIsTheRoot := func(tree fstest.MapFS, i int) {
		tree[fmt.Sprintf("p%d/.claude/rules", i)], tree[fmt.Sprintf("docs/r%d.md", i)] = link("../.."), file("Text.\n")
	}
	DescribeTable("take time in proportion to the tree, and the run looks at its context all the while",
		func(count int, add func(tree fstest.MapFS, i int)) {
			tree := manyFiles(add, count)

			gap := longestGap(func(ctx context.Context) {
				_, err := noshow.Run(ctx, noshow.Input{FS: tree})
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(gap).To(BeNumerically("<", longestCheckGap))
		},
		Entry("folders of rules that all lead to the root", 4500, rulesFolderThatIsTheRoot),
		Entry("the same, all but one left out by claudeMdExcludes", 1500, func(tree fstest.MapFS, i int) {
			rulesFolderThatIsTheRoot(tree, i)
			tree[sharedSettings] = excludingSettings("**/docs/*.md")
		}),
		Entry("folders of skills that all lead to the root", 4000, func(tree fstest.MapFS, i int) {
			tree[fmt.Sprintf("p%d/.claude/skills", i)], tree[fmt.Sprintf("s%d/SKILL.md", i)] = link("../.."), file(missing)
		}),
		Entry("many paths that may be an alias", 400, func(tree fstest.MapFS, i int) {
			tree[fmt.Sprintf(".claude/commands/c%d.md", i)] = file(strings.Repeat("@/x/a.md\n", 250))
		}),
	)

	It("says so when claudeMdExcludes makes it look at more files behind such links than max_link_copies", func() {
		tree := manyFiles(rulesFolderThatIsTheRoot, 10)
		tree[sharedSettings] = excludingSettings("**/docs/*.md")

		Expect(runOnce(noshow.Input{FS: tree}).Complete).To(BeTrue())
		Expect(runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 99}}).Complete).To(BeTrue())
		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxLinkCopies: 89}})

		Expect(report.Notices).To(ContainElement(HaveField("Detail.Limit", "max_link_copies")))
		Expect(report.Complete).To(BeFalse())
	})
})

func manyFiles(add func(tree fstest.MapFS, i int), count int) fstest.MapFS {
	tree := fstest.MapFS{"CLAUDE.md": file("Text.\n")}
	for i := range count {
		add(tree, i)
	}
	return tree
}
