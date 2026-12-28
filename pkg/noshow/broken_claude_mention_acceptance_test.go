package noshow_test

import (
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	brokenMention  = "noshow/broken-claude-mention"
	shadowedImport = "noshow/shadowed-claude-import"
	reviewCommand  = ".claude/commands/x.md"
)

var _ = Describe("A file that a Claude Code command or skill mentions with @, and that is not there from the root, where the session starts (Claude Code 2.1.358; consensus panel round 26, Q1)", func() {
	mentioning := func(path, content string) fstest.MapFS {
		return fstest.MapFS{path: file(content), "CLAUDE.md": file("Text.\n"), "docs/a.md": file("@gone.md\n"), "src/a.ts": file(""), "logo.png": file("")}
	}
	// brokenIn returns each finding of the rule as line:column, subject and severity. Only a high one blocks.
	brokenIn := func(report noshow.Report) []string {
		found := []string{}
		for _, each := range findingsOf(report, brokenMention) {
			found = append(found, fmt.Sprintf("%d:%d %s %s", each.Range.StartLine, each.Range.StartColumn, each.Subject.Text, each.Severity))
			Expect(each.Blocking).To(Equal(each.Severity == noshow.SeverityHigh))
		}
		return found
	}

	DescribeTable("is a finding at the mention, which does not block, since the text may mean to make the file, and the run is complete (consensus panel round 27)",
		func(path, content string, want ...string) {
			report := runOnce(noshow.Input{FS: mentioning(path, content)})

			Expect(brokenIn(report)).To(Equal(append([]string{}, want...)))
			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
			Expect(report.Facts.Edges).To(BeEmpty())
		},
		Entry("each file is there", reviewCommand, "Read @docs/a.md, then @src/a.ts, and @docs/.\n"),
		Entry("in a command", reviewCommand, "Read @docs/a.md\nand @docs/gone.md now\n", "2:5 docs/gone.md medium"),
		Entry("each of several", reviewCommand, "@docs/gone.md\n@docs/gone-too.md\n", "1:1 docs/gone.md medium", "2:1 docs/gone-too.md medium"),
		Entry("in a command in a folder", ".claude/commands/git/x.md", "@docs/gone.md\n", "1:1 docs/gone.md medium"),
		Entry("in a skill", ".claude/skills/pdf/SKILL.md", "---\nname: pdf\n---\n@docs/gone.md\n", "4:1 docs/gone.md medium"),
		Entry("with punctuation after it, which Claude Code leaves out", reviewCommand, "Read @docs/gone.md, then @src/a.ts, or @src/gone.ts.\n", "1:6 docs/gone.md medium", "1:40 src/gone.ts medium"),
		Entry("in a tag of its own", reviewCommand, "<rules>\n@docs/gone.md\n</rules>\n", "2:1 docs/gone.md medium"),
		Entry("a picture written as a path", reviewCommand, "@./gone.png\n", "1:1 ./gone.png medium"),
		Entry("a configuration file", reviewCommand, "@package.json\n", "1:1 package.json medium"),
		Entry("a name that may be a package or code", reviewCommand, "Use @acme/chart.js and @main.py\n", "1:5 acme/chart.js low", "1:24 main.py low"),
		Entry("a name that reads as prose", reviewCommand, "Ask @reviewer about @types/node and @media queries, or @me@example.org\n"),
		Entry("an email address", reviewCommand, "Write to a@docs/gone.md\n"),
		Entry("a path with a backslash", reviewCommand, "Read @docs\\a.md\n", `1:6 docs\a.md high`),
		Entry("a path with an escaped space, though the file is there", ".claude/commands/my notes.md", "Read @.claude/commands/my\\ notes.md\n", "1:6 .claude/commands/my notes.md high"),
		Entry("in the frontmatter, which Claude Code does not read", reviewCommand, "---\ndescription: see @docs/gone.md\n---\nGo.\n"),
		Entry("a path that Claude Code fills in", reviewCommand, "@docs/$ARGUMENTS.md @docs/$1.md @docs/$0/x.md @docs\\$ARGUMENTS.md @${CLAUDE_SESSION_ID}/x.md\n"),
		Entry("a $ that Claude Code leaves as it is, as in the name of a route", reviewCommand, "@src/posts.$id.tsx @src/${name}.md\n", "1:1 src/posts.$id.tsx medium"),
		Entry("an argument that the frontmatter names", reviewCommand, "---\narguments: id slug\n---\n@src/$id.md @src/$slug-x.md @src/$idx.md\n", "4:29 src/$idx.md medium"),
		Entry("arguments that the frontmatter lists", reviewCommand, "---\narguments: [id, slug]\n---\n@src/$id.md @src/$slug.md @src/$other.md\n", "4:27 src/$other.md medium"),
		Entry("an argument list that is no YAML, from which Claude Code takes no name", reviewCommand, "---\narguments: [id\n---\n@src/$id.md\n", "4:1 src/$id.md medium"),
		Entry("a backslash after a path that is there, which nobody has tried in Claude Code", reviewCommand, "Read @docs/a.md\\b.md\n", `1:6 docs/a.md\b.md medium`),
		Entry("a missing file with an escaped space in its name", reviewCommand, "@docs/gone\\ x.md\n", "1:1 docs/gone x.md medium"),
		Entry("a picture that is there", reviewCommand, "@./logo.png\n"),
	)

	DescribeTable("gives nothing in code or a comment, where it is likely an example",
		func(content string) {
			report := runOnce(noshow.Input{FS: mentioning(reviewCommand, content)})

			Expect(report.Findings).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		},
		Entry("a fenced block", "```\n@docs/gone.md\n```\n"),
		Entry("a fenced block in a list", "1. Run\n\n   ~~~sh\n   cat @docs/gone.md\n   ~~~\n"),
		Entry("an indented block", "Text.\n\n    @docs/gone.md\n"),
		Entry("a code span", "Run ` @docs/gone.md ` now\n"),
		Entry("a code span over two lines", "Run `git diff\n@docs/gone.md` now\n"),
		Entry("right after a backtick, which Claude Code does not read", "Run `@docs/gone.md`\n"),
		Entry("a comment", "<!-- @docs/gone.md -->\n"),
		Entry("a comment in a line", "See <!-- @docs/gone.md --> this\n"),
		Entry("a <pre> block", "<pre>\n@docs/gone.md\n</pre>\n"),
		Entry("a file beside the command", "Run ` @y.md ` now\n"),
	)

	DescribeTable("goes on after code and comments",
		func(content, want string) {
			Expect(brokenIn(runOnce(noshow.Input{FS: mentioning(reviewCommand, content)}))).To(Equal([]string{want}))
		},
		Entry("before a code span and a comment", "Run @docs/gone.md with `x` <!-- y -->\n", "1:5 docs/gone.md medium"),
		Entry("after a code span", "Run `x` @docs/gone.md\n", "1:9 docs/gone.md medium"),
		Entry("after a backtick that closes nothing", "Run `x @docs/gone.md\n", "1:8 docs/gone.md medium"),
		Entry("after a backtick with a backslash", "Run \\`x @docs/gone.md `\n", "1:9 docs/gone.md medium"),
		Entry("after a comment", "See <!-- x --> @docs/gone.md\n", "1:16 docs/gone.md medium"),
		Entry("after a comment that does not end", "See <!-- x @docs/gone.md\n", "1:12 docs/gone.md medium"),
		Entry("after a fenced block", "```\nx\n```\n@docs/gone.md\n", "4:1 docs/gone.md medium"),
		Entry("in a second line of a paragraph", "a\nb @docs/gone.md\n", "2:3 docs/gone.md medium"),
		Entry("in a quote", "> a\n> @docs/gone.md\n", "2:3 docs/gone.md medium"),
	)

	DescribeTable("names a file that is beside the command or skill, where Claude Code does not look, and says where to write the path from",
		func(path, beside, content, want string) {
			tree := mentioning(path, content)
			tree[beside] = file("Text.\n")

			report := runOnce(noshow.Input{FS: tree})

			Expect(brokenIn(report)).To(Equal([]string{want}))
			Expect(findingsOf(report, brokenMention)[0].Remediation).To(Equal("Claude Code reads this path from the folder the session starts in; write it from the repository's root."))
		},
		Entry("a skill's own file", ".claude/skills/pdf/SKILL.md", ".claude/skills/pdf/forms.md", "Read @forms.md\n", "1:6 forms.md high"),
		Entry("a script, which would pass for a package elsewhere", ".claude/skills/pdf/SKILL.md", ".claude/skills/pdf/scripts/fill.py", "Run @scripts/fill.py\n", "1:5 scripts/fill.py high"),
		Entry("a name with no extension", ".claude/skills/pdf/SKILL.md", ".claude/skills/pdf/LICENSE", "See @LICENSE\n", "1:5 LICENSE high"),
		Entry("a path up from a command's folder", ".claude/commands/git/x.md", "docs/b.md", "@../../../docs/b.md\n", "1:1 ../../../docs/b.md high"),
	)

	DescribeTable("does not take a command or skill beside it for the file, since the text may name one that it makes, and never leads an agent to write to that command (consensus panel round 27, the coordinator's call after the review's second round, R2-H1)",
		func(path, content string, want ...string) {
			tree := mentioning(path, content)
			tree[".claude/commands/plan.md"], tree[".claude/skills/pdf/forms.md"] = file("Text.\n"), file("Text.\n")
			tree[path] = file(content)

			found := findingsOf(runOnce(noshow.Input{FS: tree}), brokenMention)

			Expect(brokenIn(runOnce(noshow.Input{FS: tree}))).To(Equal(append([]string{}, want...)))
			for _, each := range found {
				Expect(each.Remediation).To(HavePrefix("If the text reads this file and the path is wrong, fix the path"))
				Expect(each.Remediation).To(ContainSubstring("If a step creates or changes the file, or it is optional, the mention can stay"))
			}
		},
		Entry("the command itself", ".claude/commands/plan.md", "Write the plan to @plan.md when done.\n", "1:19 plan.md medium"),
		Entry("another command", ".claude/commands/s.md", "Read @plan.md and do the next step\n", "1:6 plan.md medium"),
		Entry("the skill itself", ".claude/skills/pdf/SKILL.md", "Write @SKILL.md\n", "1:7 SKILL.md medium"),
		Entry("another command, by a path up", ".claude/commands/git/s.md", "Read @../plan.md\n", "1:6 ../plan.md medium"),
	)

	It("gives nothing for the name of a command beside it that git ignores at the root", func() {
		tree := mentioning(".claude/commands/s.md", "Read @plan.md and do the next step\n")
		tree[".claude/commands/plan.md"], tree[".gitignore"] = file("Text.\n"), file("/plan.md\n")

		Expect(runOnce(noshow.Input{FS: tree}).Findings).To(BeEmpty())
	})

	It("still blocks where a skill's own file is beside it, a command elsewhere or not", func() {
		tree := mentioning(".claude/skills/pdf/SKILL.md", "Read @forms.md\n")
		tree[".claude/skills/pdf/forms.md"], tree[".claude/commands/forms.md"] = file("Text.\n"), file("Text.\n")

		Expect(brokenIn(runOnce(noshow.Input{FS: tree}))).To(Equal([]string{"1:6 forms.md high"}))
	})

	It("says what is wrong, how to fix it, and that a name may be no file", func() {
		found := findingsOf(runOnce(noshow.Input{FS: mentioning(reviewCommand, "See @docs/gone.md, @docs\\a.md, @acme/chart.js\n")}), brokenMention)

		Expect(found).To(HaveLen(3))
		backslash, missing, soft := found[0], found[1], found[2]
		Expect([]any{missing.Path, missing.Severity, missing.Confidence, missing.Basis, missing.Evidence.Text}).To(Equal([]any{reviewCommand, noshow.SeverityMedium, noshow.ConfidenceMedium, noshow.BasisHeuristic, "@docs/gone.md"}))
		Expect(missing.Problem).To(HavePrefix("This @ mention names a file that is not in the repository"))
		Expect(missing.Remediation).To(ContainSubstring("from the repository's root"))
		Expect(backslash.Problem).To(ContainSubstring("backslash"))
		Expect([]any{backslash.Severity, backslash.Confidence, backslash.Basis}).To(Equal([]any{noshow.SeverityHigh, noshow.ConfidenceHigh, noshow.BasisDeterministic}))
		Expect([]any{soft.Severity, soft.Confidence, soft.Basis}).To(Equal([]any{noshow.SeverityLow, noshow.ConfidenceLow, noshow.BasisHeuristic}))
		Expect(soft.Remediation).To(HavePrefix("Noshow cannot tell"))
	})

	DescribeTable("a path alias that starts with @/ may be code, so it does not block",
		func(content string, want ...string) {
			tree := mentioning(reviewCommand, content)
			tree["web/src/ui/b.tsx"] = file("")

			report := runOnce(noshow.Input{FS: tree})

			Expect(brokenIn(report)).To(Equal(append([]string{}, want...)))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("whose file is there from the root", "Read @/docs/a.md\n", "1:6 /docs/a.md low"),
		Entry("whose file is there from another folder", "Read @/ui/b.tsx\n", "1:6 /ui/b.tsx low"),
		Entry("in code", "Read ` @/docs/a.md `\n"),
		Entry("with no extension", "Import from @/components or @/lib\n"),
	)

	DescribeTable("outside the repository, where Claude Code loads it without asking, is a notice that leaves the run incomplete",
		func(content string, why noshow.NoticeReason, column int) {
			tree := mentioning(reviewCommand, content)
			tree["docs/out.md"] = link("../../out.md")

			report := runOnce(noshow.Input{FS: tree})

			Expect(report.Findings).To(BeEmpty())
			Expect(report.Notices).To(ContainElement(notice(noshow.NoticeImportOutsideRoot, reviewCommand, true, noshow.NoticeDetail{Reason: why, Line: 1, Column: column})))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("in the home folder", "@~/notes.md\n", noshow.ReasonHome, 1),
		Entry("an absolute path", "Read @/etc/hosts.txt\n", noshow.ReasonAbsolute, 6),
		Entry("above the root, with punctuation, which Claude Code leaves out", "Read @../b.ts.\n", noshow.ReasonAboveRoot, 6),
		Entry("through a link", "Read @docs/out.md\n", noshow.ReasonSymlink, 6),
		Entry("in code, which Claude Code reads too", "Read ` @~/notes.md `\n", noshow.ReasonHome, 8),
	)

	It("gives the same notice in code for a path up that the command's own folder holds", func() {
		report := runOnce(noshow.Input{FS: mentioning(".claude/commands/git/x.md", "Run ` @../../../docs/a.md ` now\n")})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeFalse())
	})

	It("gives no notice of a folder above the root", func() {
		Expect(runOnce(noshow.Input{FS: mentioning(reviewCommand, "See @../ and @../..\n")}).Notices).To(BeEmpty())
	})

	It("gives one finding for a command that is a link to another, which lists the other path", func() {
		tree := mentioning(reviewCommand, "@docs/gone.md\n")
		tree[".claude/commands/y.md"], tree[".claude/agents/a.md"] = link("x.md"), link("../commands/x.md")

		found := findingsOf(runOnce(noshow.Input{FS: tree}), brokenMention)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(reviewCommand))
		Expect(found[0].RelatedLocations).To(Equal([]noshow.Location{{Path: ".claude/commands/y.md", Range: found[0].Range}}))
		tree[".claude/commands/z.md"] = link("x.md")
		limited := findingsOf(runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxRelatedLocations: 1}}), brokenMention)[0]
		Expect([]int{len(limited.RelatedLocations), limited.RelatedLocationsLeftOut}).To(Equal([]int{1, 1}))
	})

	It("looks beside the first of the paths to one command", func() {
		tree := mentioning(reviewCommand, "@y.txt\n")
		tree[".claude/commands/y.txt"], tree[".claude/commands/z/x.md"] = file("Text.\n"), link("../x.md")

		found := findingsOf(runOnce(noshow.Input{FS: tree}), brokenMention)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Remediation).To(ContainSubstring("write it from the repository's root"))
	})

	It("tells a missing file whose name holds a space from one that is there", func() {
		found := findingsOf(runOnce(noshow.Input{FS: mentioning(reviewCommand, "@docs/gone\\ x.md\n")}), brokenMention)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Problem).To(HavePrefix("This @ mention names a file that is not in the repository"))
	})

	It("reads a command that a memory file imports both ways: its imports from its folder, its mentions from the root", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{"CLAUDE.md": file("@.claude/commands/x.md\n"), reviewCommand: file("@docs/a.md\n"), "docs/a.md": file("Text.\n")}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/a.md"}))
		Expect(brokenIn(report)).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})

	It("says so where a command mentions more files than max_edges, and still reports those it read", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("Text.\n"), reviewCommand: file("@gone.md @a.md @gone-too.md\n"), "a.md": file("")}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxEdges: 2}})

		Expect(brokenIn(report)).To(Equal([]string{"1:1 gone.md medium"}))
		expectNotices(report, limitReached(reviewCommand, "max_edges", 2))
	})

	It("keeps the first in the file up to max_findings_per_rule, a path alias among them", func() {
		report := runOnce(noshow.Input{FS: mentioning(reviewCommand, "@/docs/a.md @docs/gone.md\n"), Limits: noshow.Limits{MaxFindingsPerRule: 1}})

		Expect(brokenIn(report)).To(Equal([]string{"1:1 /docs/a.md low"}))
	})

	It("keeps the first findings up to max_findings_per_rule, and counts the rest", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("Text.\n"), reviewCommand: file("@gone.md\n@gone.md\n"), ".claude/commands/y.md": file("@gone.md\n")}

		report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 1}})

		Expect(brokenIn(report)).To(Equal([]string{"1:1 gone.md medium"}))
		Expect(report.Notices).To(Equal([]noshow.Notice{notice(noshow.NoticeLimitReached, ".", true, noshow.NoticeDetail{Limit: "max_findings_per_rule", Value: 1, RuleID: brokenMention, Count: 2})}))
	})

	It("gives a notice for a path that it cannot look at", func() {
		tree := mentioning(reviewCommand, "@node_modules/a.md\n")
		tree["node_modules/a.md"] = file("")

		report := runOnce(noshow.Input{FS: failingPathsFS{tree: tree, failing: map[string]error{"lstat:node_modules/a.md": fs.ErrPermission}}})

		Expect(report.Findings).To(BeEmpty())
		expectNotices(report, notice(noshow.NoticeUnreadableFile, "node_modules/a.md", true, reason(noshow.ReasonPermission)))
	})

	It("is not affected by claudeMdExcludes, which is for memory files", func() {
		tree := mentioning(reviewCommand, "@docs/a.md @docs/gone.md\n")
		tree[sharedSettings] = excludingSettings("**/docs/a.md")

		report := runOnce(noshow.Input{FS: tree})

		Expect(brokenIn(report)).To(Equal([]string{"1:12 docs/gone.md medium"}))
		Expect(report.Notices).To(BeEmpty())
	})

	It("costs time in proportion to the text", func() {
		content := strings.Repeat("` <!-- \\` @x/y ", 60_000)

		report := runOnce(noshow.Input{FS: fstest.MapFS{"CLAUDE.md": file("Text.\n"), reviewCommand: file(content)}, Limits: noshow.Limits{MaxEdges: 100_000}})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})
})
