package doctor_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What doctor takes for granted about a coding agent (consensus panel rounds 22, Q4, and 25, Q2 and Q7; the maintainer, 2026-12-26)", func() {
	Describe("inputs.harness_assumptions", func() {
		assumptions := func(tree fstest.MapFS) []doctor.HarnessAssumption {
			return runOnce(doctor.Input{FS: tree}).Inputs.HarnessAssumptions
		}

		It("lists the same assumptions for every tree, by id, each with what was checked, when and where", func() {
			listed := assumptions(fstest.MapFS{})

			Expect(assumptions(fstest.MapFS{"CLAUDE.md": file("@./gone.md\n"), sharedSettings: excludingSettings("**/CLAUDE.md")})).To(Equal(listed))
			ids := []string{}
			for _, each := range listed {
				ids = append(ids, each.ID)
				Expect(each.Text).To(HaveSuffix("."), each.ID)
				Expect(each.Source).To(HavePrefix("https://"), each.ID)
				Expect([]string{each.Harness, each.Version, each.Checked}).NotTo(ContainElement(""), each.ID)
			}
			Expect(ids).To(Equal(sorted(ids)))
			Expect(ids).To(ContainElements(settingsAccepted, excludesPlace, ruleOrder, "at_slash_is_path_alias", "claude_frontmatter_reader",
				"claude_import_grammar", "claude_mentions_from_session_folder", "claude_project_instructions_default", "codex_instruction_files",
				"nothing_outside_repository", "session_starts_at_root", "vs_code_frontmatter_reader"))
		})

		It("is part of the report's JSON, with nothing left out", func() {
			body, err := json.Marshal(runOnce(doctor.Input{FS: fstest.MapFS{}}))
			Expect(err).NotTo(HaveOccurred())

			Expect(string(body)).To(ContainSubstring(`"harness_assumptions":[{"id":"at_slash_is_path_alias","harness":"claude","text":"`))
		})

		It("gives each run a list of its own", func() {
			assumptions(fstest.MapFS{})[0].ID = "changed"

			Expect(assumptions(fstest.MapFS{})[0].ID).To(Equal("at_slash_is_path_alias"))
		})
	})

	DescribeTable("a settings file whose claudeMdExcludes leaves a file out may be one Claude Code refuses for another key, so the run is complete only when nothing blocking would change",
		func(tree fstest.MapFS, blocked []string, incomplete bool) {
			report := runOnce(doctor.Input{FS: tree})

			Expect(subjectsOf(report, malformedImport)).To(Equal(blocked))
			Expect(unverifiedIn(report)).To(ContainElement(SatisfyAll(HaveField("Detail.Assumption", settingsAccepted), HaveField("Path", sharedSettings), HaveField("Incomplete", incomplete))))
			Expect(report.Complete).To(Equal(!incomplete))
		},
		Entry("the file it leaves out is sound", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("Text.\n")}, []string{}, false),
		Entry("the file it leaves out has a missing import", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("@./gone.md\n")}, []string{}, true),
		Entry("the same missing import in a file that git ignores", ignoring("old/CLAUDE.md\n", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("@./gone.md\n")}), []string{}, true),
		Entry("the file it leaves out has a missing import that may be prose, which does not block", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("See @chart.js\n")}, []string{}, false),
		Entry("the file it leaves out imports a picture, which does not block", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("@./logo.png\n"), "old/logo.png": file("")}, []string{}, false),
		Entry("the file it leaves out is ignored and too large to read", ignoring("CLAUDE.local.md\n", fstest.MapFS{
			sharedSettings: settingsWithMore("**/CLAUDE.local.md"), "CLAUDE.local.md": file(strings.Repeat("a\n", 1<<19) + "a\n")}), []string{}, true),
		Entry("the import it leaves out has a missing import", fstest.MapFS{
			sharedSettings: settingsWithMore("**/docs/a.md"), "CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("@./gone.md\n")}, []string{}, true),
		Entry("the AGENTS.md that it opens has a missing import, which then would not be loaded", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("Text.\n"), "old/AGENTS.md": file("@./gone.md\n")}, []string{"./gone.md"}, true),
		Entry("the file it leaves out makes another import too deep", chainWith(map[string]*fstest.MapFile{
			sharedSettings: settingsWithMore("**/.claude/CLAUDE.md"), ".claude/CLAUDE.md": file("@../a1.md\n"), ".claude/rules/r.md": file("@../../a4.md\n")}), []string{}, true),
		Entry("the file it leaves out imports one outside the repository, so nobody knows what it holds", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("@~/notes.md\n")}, []string{}, true),
		Entry("the file it leaves out is a link out of the repository", fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": link("../../team.md")}, []string{}, true),
	)

	DescribeTable("a settings file that holds nothing Claude Code could refuse it for is one it accepts, so there is no other reading (consensus panel round 26, Q4)",
		func(settings string, isSure bool) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{sharedSettings: file(settings), "old/CLAUDE.md": file("@./gone.md\n")}})

			Expect(report.Notices).To(ContainElement(excluded("old/CLAUDE.md")))
			Expect(unverifiedIn(report)).To(HaveLen(map[bool]int{false: 1}[isSure]))
			Expect(report.Complete).To(Equal(isSure))
		},
		Entry("claudeMdExcludes alone", `{"claudeMdExcludes":["**/old/CLAUDE.md"]}`, true),
		Entry("with a $schema that is text", `{"$schema":"https://json.schemastore.org/claude-code-settings.json","claudeMdExcludes":["**/old/CLAUDE.md"]}`, true),
		Entry("with a $schema that is no text", `{"$schema":3,"claudeMdExcludes":["**/old/CLAUDE.md"]}`, false),
		Entry("with a $schema that is a list", `{"$schema":["x"],"claudeMdExcludes":["**/old/CLAUDE.md"]}`, false),
		Entry("with a $schema given twice, the last as text", `{"$schema":3,"$schema":"x","claudeMdExcludes":["**/old/CLAUDE.md"]}`, true),
		Entry("with a $schema given twice, the last as none", `{"$schema":"x","$schema":3,"claudeMdExcludes":["**/old/CLAUDE.md"]}`, false),
		Entry("with claudeMdExcludes given twice, the last as a list", `{"claudeMdExcludes":3,"claudeMdExcludes":["**/old/CLAUDE.md"]}`, true),
		Entry("with any other key before it", `{"model":"x","claudeMdExcludes":["**/old/CLAUDE.md"]}`, false),
		Entry("with any other key after it", `{"claudeMdExcludes":["**/old/CLAUDE.md"],"env":{}}`, false),
	)

	It("says what to do about an excluded link out of the repository where that is what it cannot tell", func() {
		tree := fstest.MapFS{sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": link("../../team.md")}

		Expect(unverifiedIn(runOnce(doctor.Input{FS: tree}))[0].Detail.Fix).To(Equal("move the file that the link leads to into the repository, or remove the link"))
		tree["old/CLAUDE.md"] = file("@./gone.md\n")
		Expect(unverifiedIn(runOnce(doctor.Input{FS: tree}))[0].Detail.Fix).To(BeEmpty())
	})

	DescribeTable("compares the imports of files that Claude Code takes for loaded too, which block (consensus panel round 26, Q2)",
		func(settings *fstest.MapFile, shadowed int, incomplete bool) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{
				sharedSettings: settings, "pk/CLAUDE.md": file("Text.\n"), "pk/AGENTS.md": file("@../docs/x.md\n"), "pk/sub/AGENTS.md": file("@../../docs/x.md\n"), "docs/x.md": file("Text.\n"),
			}})

			Expect(findingsOf(report, shadowedImport)).To(HaveLen(shadowed))
			Expect(report.Complete).To(Equal(!incomplete))
		},
		Entry("the pattern takes away the CLAUDE.md that hides them", settingsWithMore("**/pk/CLAUDE.md"), 0, true),
		Entry("the pattern does so for sure", excludingSettings("**/pk/CLAUDE.md"), 0, false),
		Entry("the pattern does so in one folder", excludingSettings("**/app/pk/CLAUDE.md"), 1, true),
		Entry("the pattern is about another file", settingsWithMore("**/other/CLAUDE.md"), 1, false),
	)

	It("says nothing of settings that leave no file out", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{sharedSettings: excludingSettings("**/none/CLAUDE.local.md"), "CLAUDE.md": file("Text.\n")}})

		Expect(report.Notices).To(BeEmpty())
	})

	DescribeTable("a pattern of claudeMdExcludes is matched with the path from the disk's root, which doctor does not know, so it works out every place that changes what loads",
		func(tree fstest.MapFS, incomplete bool) {
			report := runOnce(doctor.Input{FS: tree})

			Expect(unverifiedIn(report)).To(ContainElement(unverified(excludesPlace, sharedSettings, incomplete)))
			Expect(report.Complete).To(Equal(!incomplete))
		},
		Entry("in a folder app, the root's CLAUDE.md is left out, which changes nothing", fstest.MapFS{
			sharedSettings: excludingSettings("**/app/CLAUDE.md"), "CLAUDE.md": file("Text.\n")}, false),
		Entry("in a folder app, AGENTS.md is loaded, whose import is missing", fstest.MapFS{
			sharedSettings: excludingSettings("**/app/CLAUDE.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@./gone.md\n")}, true),
		Entry("in a folder app, AGENTS.md is loaded, and all it leads to is there", fstest.MapFS{
			sharedSettings: excludingSettings("**/app/CLAUDE.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@docs/a.md\n"), "docs/a.md": file("Text.\n")}, false),
		Entry("in a folder app, a file that only the AGENTS.md leads to is left out by a second pattern in a folder web", fstest.MapFS{
			sharedSettings: excludingSettings("**/app/CLAUDE.md", "**/web/docs/a.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@docs/a.md\n"), "docs/a.md": file("Text.\n")}, false),
		Entry("in a folder app, the missing import of the root's CLAUDE.md is not loaded", fstest.MapFS{
			sharedSettings: excludingSettings("**/app/CLAUDE.md"), "CLAUDE.md": file("@./gone.md\n")}, true),
		Entry("a path on one machine", fstest.MapFS{
			sharedSettings: excludingSettings("/home/me/app/CLAUDE.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@./gone.md\n")}, true),
		Entry("a count of folders from the disk's root", fstest.MapFS{
			sharedSettings: excludingSettings("/*/*/CLAUDE.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@./gone.md\n")}, true),
		Entry("a pattern turned round, which leaves out nothing only in a folder app", fstest.MapFS{
			sharedSettings: excludingSettings("!**/app/**"), "CLAUDE.md": file("@./gone.md\n")}, true),
		Entry("a wildcard in the name of the folder", fstest.MapFS{
			sharedSettings: excludingSettings("**/ap[a-p]-*/CLAUDE.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@./gone.md\n")}, true),
		Entry("in a folder web, a file that only the AGENTS.md there leads to is not left out by a second pattern", fstest.MapFS{
			sharedSettings: excludingSettings("**/w*/CLAUDE.md", "**/[^w]*/docs/a.md"), "CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@docs/a.md\n"), "docs/a.md": file("@./gone.md\n")}, true),
		Entry("more patterns for other folders than doctor works out", fstest.MapFS{
			sharedSettings: excludingSettings("**/*a*/CLAUDE.md", "**/*b*/p/CLAUDE.md", "**/*c*/q/CLAUDE.md", "**/*d*/r/CLAUDE.md", "**/*e*/s/CLAUDE.md"),
			"CLAUDE.md":    file("Text.\n"), "p/CLAUDE.md": file("Text.\n"), "q/CLAUDE.md": file("Text.\n"), "r/CLAUDE.md": file("Text.\n"), "s/CLAUDE.md": file("Text.\n")}, true),
		Entry("two patterns, each for another folder, and the second one matters", fstest.MapFS{
			sharedSettings: excludingSettings("**/app/pkg/CLAUDE.md", "**/web/CLAUDE.md"), "CLAUDE.md": file("Text.\n"), "pkg/CLAUDE.md": file("Text.\n"), "AGENTS.md": file("@./gone.md\n")}, true),
	)

	DescribeTable("says nothing of the place where no place changes what loads",
		func(pattern string) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{sharedSettings: excludingSettings(pattern), "CLAUDE.md": file("@./gone.md\n"), "pkg/CLAUDE.md": file("Text.\n")}})

			Expect(unverifiedIn(report)).NotTo(ContainElement(HaveField("Detail.Assumption", excludesPlace)))
		},
		Entry("a name at any depth", "**/CLAUDE.md"),
		Entry("everything", "**"),
		Entry("a folder below any other", "**/*/CLAUDE.md"),
		Entry("a name with no folder, which matches nothing", "CLAUDE.md"),
		Entry("a file that is not there", "**/docs/old.md"),
		Entry("the root of the disk, which holds no repository", "/CLAUDE.md"),
	)

	DescribeTable("the order of the rules in one folder is not known, so the run is complete only when no order makes an import too deep",
		func(roots map[string]string, want ...doctor.Notice) {
			report := runOnce(doctor.Input{FS: chainFrom(roots)})

			expectNoImportFindings(report)
			Expect(report.Notices).To(Equal(append([]doctor.Notice{}, want...)))
			Expect(report.Complete).To(Equal(!slices.ContainsFunc(want, func(given doctor.Notice) bool { return given.Incomplete })))
		},
		Entry("the long way in one rule and the short way in another", map[string]string{
			".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a4.md\n"}, unverified(ruleOrder, ".claude/rules", true)),
		Entry("the same in a package", map[string]string{
			"pkg/.claude/rules/a.md": "@../../../a1.md\n", "pkg/.claude/rules/b.md": "@../../../a4.md\n"}, unverified(ruleOrder, "pkg/.claude/rules", true)),
		Entry("the short way in CLAUDE.local.md, after rules that share a part of the long one", map[string]string{
			".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a2.md\n", "CLAUDE.local.md": "@a4.md\n"}, unverified(ruleOrder, ".claude/rules", true)),
		Entry("two rules that share a short way", map[string]string{".claude/rules/a.md": "@../../a4.md\n", ".claude/rules/b.md": "@../../a4.md\n"}),
		Entry("two rules that share the end of a way, which no order takes past the fourth level", map[string]string{
			".claude/rules/a.md": "@../../a3.md\n", ".claude/rules/b.md": "@../../a4.md\n"}),
		Entry("both ways in two rules, and the short one again in a package, where Claude Code starts afresh", map[string]string{
			".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a4.md\n", "pkg/CLAUDE.md": "@../a4.md\n"}),
		Entry("two rules that share a file with imports, and one no order takes past the fourth level, whose import is loaded anyway", map[string]string{
			".claude/rules/a.md": "@../../a3.md\n@../../b1.md\n", ".claude/rules/b.md": "@../../a3.md\n@../../b1.md\n",
			"b1.md": "@b2.md\n", "b2.md": "@b3.md\n", "b3.md": "@b4.md\n", "b4.md": "@a3.md\n"}),
		Entry("the long way in a folder below, whose order is known", map[string]string{
			"pkg/.claude/rules/a.md": "@../../../a1.md\n", "pkg/.claude/rules/b.md": "@../../../a2.md\n", "pkg/sub/CLAUDE.md": "@../../a0.md\n", "a0.md": "@a1.md\n", "a5.md": "Text.\n"},
			unverified(ruleOrder, "pkg/.claude/rules", true)),
		Entry("both ways in two rules, and the long way in one of two folders below, beside one whose rules share a file", map[string]string{
			"p/.claude/rules/a.md": "@../../../a1.md\n", "p/.claude/rules/b.md": "@../../../a2.md\n", "p/x/.claude/rules/a.md": "@../../../../c4.md\n", "p/x/.claude/rules/b.md": "@../../../../c4.md\n",
			"c4.md": "@c5.md\n", "c5.md": "Text.\n", "p/y/CLAUDE.md": "@../../a0.md\n", "a0.md": "@a1.md\n", "a5.md": "Text.\n"},
			unverified(ruleOrder, "p/.claude/rules", true)),
		Entry("both ways in two rules, where the import at the end is loaded another way too", map[string]string{
			".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a4.md\n", "CLAUDE.md": "@a5.md\n"}, unverified(ruleOrder, ".claude/rules", false)),
	)

	It("leaves the run complete where another order changes nothing that blocks", func() {
		report := runOnce(doctor.Input{FS: chainFrom(map[string]string{
			".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a4.md\n", "a4.md": "See @chart.js\n"})})

		Expect(report.Notices).To(Equal([]doctor.Notice{unverified(ruleOrder, ".claude/rules", false)}))
	})

	It("gives no notice where the file that two orders reach otherwise holds an @ in an HTML block alone, which imports nothing", func() {
		report := runOnce(doctor.Input{FS: chainFrom(map[string]string{
			".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a4.md\n", "a4.md": "<rules>\n@a5.md\n</rules>\n", "a5.md": "Text.\n"})})

		Expect(report.Notices).To(BeEmpty())
	})

	It("marks a run complete that has only such notices, and lists none among the causes of an incomplete one", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("Text.\n")}})

		Expect(unverifiedIn(report)).To(HaveLen(1))
		Expect(report.IncompleteCauses).To(BeEmpty())
	})

	It("keeps such a notice from marking a run incomplete that is so for a reason of its own", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			sharedSettings: settingsWithMore("**/old/CLAUDE.md"), "old/CLAUDE.md": file("Text.\n"), "CLAUDE.md": file("@~/notes.md\n")}})

		Expect(unverifiedIn(report)).To(HaveEach(HaveField("Incomplete", false)))
		Expect(report.IncompleteCauses).To(ConsistOf(HaveField("Code", doctor.NoticeImportOutsideRoot)))
	})

	It("gives them after the notices of the import checks, and works a second reading out without opening a file twice", func() {
		fsys := newImportRecordingFS(fstest.MapFS{
			sharedSettings: settingsWithMore("**/app/old/CLAUDE.md", "**/old/CLAUDE.md"), "old/CLAUDE.md": file("@../docs/a.md\n"), "docs/a.md": file("@./gone.md\n"), "AGENTS.md": file("@docs/a.md\n"),
		})

		report := runOnce(doctor.Input{FS: fsys})

		Expect(report.Notices).To(Equal([]doctor.Notice{excluded("old/CLAUDE.md"), unverified(settingsAccepted, sharedSettings, false)}))
		Expect([]int{fsys.calls("open:docs/a.md"), fsys.calls("open:old/CLAUDE.md")}).To(Equal([]int{1, 1}))
	})
})

// chainWith is chainFrom's chain beside files.
func chainWith(files map[string]*fstest.MapFile) fstest.MapFS {
	tree := chainFrom(nil)
	for name, each := range files {
		tree[name] = each
	}
	return tree
}
