package doctor_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func excludingSettings(patterns ...string) *fstest.MapFile {
	body, err := json.Marshal(map[string][]string{"claudeMdExcludes": patterns})
	if err != nil {
		panic(err)
	}
	return file(string(body))
}

func excluded(path string) doctor.Notice {
	return notice(doctor.NoticeExcludedAgentFile, path, false, doctor.NoticeDetail{})
}

func excludesNotRead(why doctor.NoticeReason, count int) doctor.Notice {
	return notice(doctor.NoticeCheckFailed, ".claude/settings.json", true, doctor.NoticeDetail{Reason: why, Count: count})
}

var _ = Describe("claudeMdExcludes in the repository's own .claude/settings.json (consensus panel round 22, Q3)", func() {
	const settings = ".claude/settings.json"

	It("keeps doctor from following the imports of a file it names, with a notice", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			settings: excludingSettings("**/vendor/CLAUDE.md"), "CLAUDE.md": file("@./gone.md\n"), "vendor/CLAUDE.md": file("@./gone-too.md\n"),
		}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
		expectNotices(report, excluded("vendor/CLAUDE.md"), unverified(settingsAccepted, settings, true), unverified(excludesPlace, settings, true))
	})

	It("records an import of a file it names as excluded, and follows nothing in it", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			settings: excludingSettings("**/docs/old.md"), "CLAUDE.md": file("@docs/old.md\n"), "docs/old.md": file("@./gone.md\n"),
		}})

		expectNoFindings(report)
		Expect(edgeStatuses(report)).To(Equal([][2]string{{"docs/old.md", string(doctor.EdgeExcluded)}}))
	})

	It("takes /** at the end of a pattern for the file itself, but not after a star, as Claude Code does", func() {
		loadedWith := func(pattern string) []string {
			_, loaded := doctor.RunHearingLoads(doctor.Input{FS: fstest.MapFS{settings: excludingSettings(pattern), "CLAUDE.md": file("Text.\n")}})
			return loaded
		}

		Expect(loadedWith("**/CLAUDE.md/**")).To(BeEmpty())
		Expect(loadedWith("**/CLAUDE*/**")).To(Equal([]string{"CLAUDE.md"}))
	})

	It("reads a group that may be left out when it does not come right after /**/", func() {
		_, loaded := doctor.RunHearingLoads(doctor.Input{FS: fstest.MapFS{
			settings: excludingSettings("**/pkg/**/CLAUDE?(.local).md"), "CLAUDE.md": file("Text.\n"), "pkg/CLAUDE.md": file("Text.\n"), "pkg/a/CLAUDE.local.md": file("Text.\n"),
		}})

		Expect(loaded).To(Equal([]string{"CLAUDE.md"}))
	})

	It("does not make an import that leads out of the repository look checked", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{settings: excludingSettings("**/shared.md"), "CLAUDE.md": file("@../shared.md\n")}})

		Expect(subjectsOf(report, externalImport)).To(Equal([]string{"../shared.md"}))
	})

	It("does not hide that a file it names is not there", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{settings: excludingSettings("**/gone.md"), "CLAUDE.md": file("@./gone.md\n")}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
	})

	DescribeTable("gives one notice for a settings file that is a link it cannot follow", func(fsys fs.FS, want doctor.Notice) {
		Expect(runOnce(doctor.Input{FS: fsys}).Notices).To(Equal([]doctor.Notice{want}))
	},
		Entry("out of the repository", fstest.MapFS{settings: link("../../settings.json")}, outsideLoaded(settings, doctor.ReasonAboveRoot)),
		Entry("out of the repository, as its folder does", fstest.MapFS{".claude": link("../../claude")}, outsideLoaded(".claude", doctor.ReasonAboveRoot)),
		Entry("over a file system that cannot read links", allButLinksFS{fstest.MapFS{settings: link("../x.json"), "x.json": file("{}")}}, unresolved(settings, doctor.ReasonNoLinkFacts)),
	)

	It("opens the way for AGENTS.md, since a CLAUDE.md that is not loaded does not stand in for it", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			settings: excludingSettings("**/CLAUDE.md"), "CLAUDE.md": file("Read this.\n"), "AGENTS.md": file("@./gone.md\n"),
		}})

		Expect(findingsOf(report, malformedImport)[0].Path).To(Equal("AGENTS.md"))
	})

	It("matches a rule by the path a link gives it and by the file's own", func() {
		for _, pattern := range []string{"**/.claude/rules/r.md", "**/team/style.md"} {
			_, loaded := doctor.RunHearingLoads(doctor.Input{FS: fstest.MapFS{
				settings: excludingSettings(pattern), ".claude/rules/r.md": link("../../team/style.md"), "team/style.md": file("Text.\n"),
			}})

			Expect(loaded).To(BeEmpty(), pattern)
		}
	})

	It("is read from a settings file that git ignores, as Claude Code reads it", func() {
		report := runOnce(doctor.Input{FS: ignoring(".claude/\n", fstest.MapFS{settings: excludingSettings("**/CLAUDE.md"), "CLAUDE.md": file("@./gone.md\n")})})

		expectNoFindings(report)
		Expect(report.Notices).To(ConsistOf(ignoredUnread(".claude"), readThoughIgnored(settings), excluded("CLAUDE.md"), unverified(settingsAccepted, settings, true)))
	})

	DescribeTable("makes the run incomplete when doctor cannot tell what it excludes",
		func(tree fstest.MapFS, want doctor.Notice) {
			tree["CLAUDE.md"] = file("@./gone.md\n")

			report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 100_000}})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
			Expect(report.Notices).To(ContainElement(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a pattern in syntax it does not read", fstest.MapFS{settings: excludingSettings("**/!(a|b)/CLAUDE.md", "**/x.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a pattern turned round twice", fstest.MapFS{settings: excludingSettings("!!/x/CLAUDE.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a wildcard in a repeated group", fstest.MapFS{settings: excludingSettings("**/+(C*|x).md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a ? at the start of a group's choice", fstest.MapFS{settings: excludingSettings("**/@(x|?LAUDE).md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a + in a group", fstest.MapFS{settings: excludingSettings("**/@(C+|x)LAUDE.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a $ in a group", fstest.MapFS{settings: excludingSettings("**/@(C$|x)LAUDE.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a ^ in a group", fstest.MapFS{settings: excludingSettings("**/@(C^|x)LAUDE.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a wildcard right after a group", fstest.MapFS{settings: excludingSettings("**/@(CLAUDE)*.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a repeated group with an empty choice", fstest.MapFS{settings: excludingSettings("**/CLAUDE*(a|).md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a group that may match nothing after /**/", fstest.MapFS{settings: excludingSettings("**/pkg/**/{x,}")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a group that may be left out after /**/", fstest.MapFS{settings: excludingSettings("**/pkg/**/?(x)CLAUDE.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a group with a star for a choice after /**/", fstest.MapFS{settings: excludingSettings("**/pkg/**/{x,*}")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("two slashes between ** and ** at the end", fstest.MapFS{settings: excludingSettings("**/pkg/**//**")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("a range beside a name in braces", fstest.MapFS{settings: excludingSettings("**/{a..e,CLAUDE}.md")}, excludesNotRead(doctor.ReasonUnsupportedPattern, 1)),
		Entry("more empty patterns than it reads", fstest.MapFS{settings: excludingSettings(make([]string, 20_000)...)}, excludesNotRead(doctor.ReasonTooLong, 20_000)),
		Entry("patterns longer than it reads", fstest.MapFS{settings: excludingSettings(strings.Repeat("a", 20_000))}, excludesNotRead(doctor.ReasonTooLong, 1)),
		Entry("a settings file past max_file_bytes", fstest.MapFS{settings: file(strings.Repeat(" ", 100_001))}, limitReached(settings, "max_file_bytes", 100_000)),
		Entry("a settings file that is a link out of the repository", fstest.MapFS{settings: link("../../settings.json")}, outsideLoaded(settings, doctor.ReasonAboveRoot)),
	)

	DescribeTable("excludes nothing with settings that Claude Code cannot read", func(body string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{settings: file(body), "CLAUDE.md": file("@./gone.md\n")}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
		Expect(report.Notices).To(BeEmpty())
	},
		Entry("a comment", `{/* c */"claudeMdExcludes":["**/CLAUDE.md"]}`),
		Entry("text after the object", `{"claudeMdExcludes":["**/CLAUDE.md"]} x`),
		Entry("a list", `["**/CLAUDE.md"]`),
		Entry("one string for the list", `{"claudeMdExcludes":"**/CLAUDE.md"}`),
		Entry("a list in the list", `{"claudeMdExcludes":[["**/CLAUDE.md"]]}`),
		Entry("a null in the list", `{"claudeMdExcludes":["**/CLAUDE.md",null]}`),
	)

	It("still reports a missing import of a file that is imported from the settings file, which it reads for the patterns too", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": file("@.claude/settings.json\n"), settings: file(`{"env": {"A": "see @./gone.md here"}}`)}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
	})

	DescribeTable("takes a link out of the repository that it keeps every agent from loading for one that hides nothing, unless Claude Code refuses the settings",
		func(path, pattern string) {
			report := runOnce(doctor.Input{FS: ignoring(settings+"\n", fstest.MapFS{settings: excludingSettings(pattern), path: link("../../../../o.md")})})

			Expect(report.Notices).To(ConsistOf(readThoughIgnored(settings), excluded(path), outsideUnloaded(path), unverified(settingsAccepted, settings, true)))
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeHarnessBehaviorUnverified, Count: 1}}))
		},
		Entry("CLAUDE.md", "CLAUDE.md", "**/CLAUDE.md"),
		Entry("a package's CLAUDE.local.md", "pkg/CLAUDE.local.md", "**/pkg/**"),
		Entry("a rule, which would need approval", ".claude/rules/r.md", "**/.claude/rules/r.md"),
	)

	It("does so for one that git ignores", func() {
		report := runOnce(doctor.Input{FS: ignoring(settings+"\nCLAUDE.local.md\n", fstest.MapFS{settings: excludingSettings("**/CLAUDE.local.md"), "CLAUDE.local.md": link("../o.md")})})

		Expect(report.Notices).To(ContainElements(excluded("CLAUDE.local.md"), outsideUnloaded("CLAUDE.local.md")))
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeHarnessBehaviorUnverified, Count: 1}}))
	})

	DescribeTable("leaves the run incomplete for a link out of the repository that some agent may load all the same",
		func(path, pattern string, want ...doctor.Notice) {
			report := runOnce(doctor.Input{FS: ignoring(settings+"\n", fstest.MapFS{settings: excludingSettings(pattern), path: link("../../../../o.md")})})

			Expect(report.Notices).To(ConsistOf(append(want, readThoughIgnored(settings))))
		},
		Entry("one that no pattern takes in", "CLAUDE.md", "**/pkg/**", outsideLoaded("CLAUDE.md", doctor.ReasonAboveRoot), unverified(excludesPlace, settings, false)),
		Entry("AGENTS.md, which Codex loads whatever Claude Code's settings say", "AGENTS.md", "**/AGENTS.md", outsideLoaded("AGENTS.md", doctor.ReasonAboveRoot)),
		Entry("a folder of rules, since doctor cannot see their names", ".claude/rules/team", "**/.claude/rules/**", outsideRule(".claude/rules/team")),
		Entry("a skill, to which the setting does not apply", ".claude/skills/s/SKILL.md", "**/.claude/**", outsideLoaded(".claude/skills/s/SKILL.md", doctor.ReasonAboveRoot)),
	)

	It("lets a presence rule decide once the only link out of the repository is one it excludes, whatever else it holds, and never asks for the file the link is at", func() {
		tree := fstest.MapFS{settings: excludingSettings("**/CLAUDE.md", "**/!(x)"), "CLAUDE.md": link("../o.md"), ".codex/config.toml": file("")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].RuleID).To(Equal("doctor/missing-agents-md"))
	})

	It("looks at its context often however many patterns there are", Serial, func() {
		tree := fstest.MapFS{settings: excludingSettings(make([]string, 340_000)...)}
		for i := range 25 {
			tree[fmt.Sprintf("p%02d/CLAUDE.md", i)] = file("Text.\n")
		}
		ctx := newGapContext()

		_, err := doctor.Run(ctx, doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(ctx.longestUntilNow()).To(BeNumerically("<", longestCheckGap))
	})

	DescribeTable("looks at its context often however hard a pattern is to read or to match", Serial, func(pattern string) {
		tree := fstest.MapFS{settings: excludingSettings(pattern)}
		for i := range 8 {
			tree[fmt.Sprintf("p%03d/%s/CLAUDE.md", i, strings.Repeat("aab", 60))] = file("Text.\n")
		}

		ctx := newGapContext()

		_, err := doctor.Run(ctx, doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(ctx.longestUntilNow()).To(BeNumerically("<", longestCheckGap))
	},
		Entry("thousands of ways to match each character", "**/*{"+strings.Repeat(",", 16_000)+"}*z"),
		Entry("braces around braces, thousands deep", strings.Repeat("{", 8_000)+strings.Repeat("}", 8_000)),
		Entry("groups in groups, thousands deep", strings.Repeat("@(a|", 3_200)+strings.Repeat(")", 3_200)),
	)
})
