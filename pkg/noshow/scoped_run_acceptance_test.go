package noshow_test

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// foundAt is one finding, short enough for a table: its rule, its path and what is at fault.
type foundAt struct{ rule, path, subject string }

func foundIn(report noshow.Report) []foundAt {
	found := []foundAt{}
	for _, finding := range report.Findings {
		found = append(found, foundAt{finding.RuleID, finding.Path, finding.Subject.Text})
	}
	return found
}

func scopedTo(tree fs.FS, paths ...string) noshow.Report {
	return runOnce(noshow.Input{FS: tree, Paths: paths})
}

// fullRunFix is what a scope-undecided notice says to do.
const (
	fullRunFix = "a check of the whole repository decides the rules that rule_ids names"
	commandFix = "nothing to fix unless a memory file in another folder, such as a CLAUDE.md there, imports this command or skill; " + fullRunFix
)

const (
	malformed = "noshow/malformed-claude-import"
	tooDeep   = "noshow/too-deep-claude-import"
	shadowed  = "noshow/shadowed-claude-import"
	external  = "noshow/external-claude-import"
	broken    = "noshow/broken-reference"
	mention   = "noshow/broken-claude-mention"
)

func undecided(path string, reason string, ids ...string) noshow.Notice {
	return notice("scope-undecided", path, false, noshow.NoticeDetail{Reason: noshow.NoticeReason(reason), RuleIDs: ids, Fix: fullRunFix})
}

// undecidedAt is the notice for an @/ path that may be a path alias.
func undecidedAt(path string, line, column int, ids ...string) noshow.Notice {
	given := undecided(path, "path_alias", ids...)
	given.Detail.Line, given.Detail.Column = line, column
	return given
}

func undecidedCommand(path string, ids ...string) noshow.Notice {
	given := undecided(path, "load_status", ids...)
	given.Detail.Fix = commandFix
	return given
}

func notChecked(path string, incomplete bool, why string) noshow.Notice {
	return notice("path-not-checked", path, incomplete, reason(noshow.NoticeReason(why)))
}

var _ = Describe("A run limited to some paths (Story 11)", func() {
	It("reports on the named files alone, and says what it covered and which rules it did not run (AC-11.2)", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("[a](gone.md)\n"), "pkg/CLAUDE.md": file("[b](lost.md)\n"), "docs/x.md": file("")}

		report := scopedTo(tree, "pkg/CLAUDE.md", "docs/x.md", "pkg/CLAUDE.md")

		Expect(report.Scope).To(Equal(noshow.Scope{
			Mode: "paths", Paths: []string{"docs/x.md", "pkg/CLAUDE.md"},
			RulesSkipped: []string{"noshow/missing-agents-md", "noshow/missing-claude-md", "noshow/missing-copilot-instructions"},
		}))
		Expect(foundIn(report)).To(Equal([]foundAt{{broken, "pkg/CLAUDE.md", "lost.md"}}))
		Expect(report.Facts.AgentFiles).To(Equal([]string{"pkg/CLAUDE.md"}))
		Expect(report.Facts.FileCount).To(Equal(2))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("refuses paths that it cannot honor", func(paths []string, want string) {
		report, err := noshow.Run(GinkgoT().Context(), noshow.Input{FS: fstest.MapFS{}, Paths: paths})

		Expect(err).To(MatchError(noshow.ErrInvalidInput))
		Expect(err.Error()).To(Equal(want))
		Expect(report).To(Equal(noshow.Report{}))
	},
		Entry("none, in a slice that is not nil", []string{}, "noshow: invalid input: Paths is empty but not nil; leave it nil to check the whole tree"),
		Entry("an absolute path, as a hook gets one", []string{"a.md", "/repo/a.md"}, `noshow: invalid input: Input.Paths[1] "/repo/a.md" is not a path from the root in the form fs.ValidPath asks for, such as docs/a.md`),
		Entry("a path that is not clean", []string{"./a.md"}, `noshow: invalid input: Input.Paths[0] "./a.md" is not a path from the root in the form fs.ValidPath asks for, such as docs/a.md`),
	)

	DescribeTable("says of a path with nothing to check that it did not check it (consensus panel round 28, Q4)", func(path string, want noshow.Notice) {
		tree := fstest.MapFS{"docs/a.md": file(""), "node_modules/p/CLAUDE.md": file("x"), "main.go": file("package main\n")}

		report := scopedTo(tree, path)

		expectNotices(report, want)
		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(Equal(!want.Incomplete))
	},
		Entry("one that is not there, as after a delete", "gone/CLAUDE.md", notChecked("gone/CLAUDE.md", false, "not_exist")),
		Entry("one below a file", "main.go/x", notChecked("main.go/x", false, "not_exist")),
		Entry("one in a folder that noshow skips by name", "node_modules/p/CLAUDE.md", notChecked("node_modules/p/CLAUDE.md", false, "skipped")),
		Entry("a folder", "docs", notChecked("docs", true, "not_regular")),
		Entry("the root", ".", notChecked(".", true, "not_regular")),
	)

	It("gives nothing for a file that no rule reads, as a full run does", func() {
		report := scopedTo(fstest.MapFS{"main.go": file("package main\n")}, "main.go")

		expectNotices(report)
		Expect(report.Complete).To(BeTrue())
	})

	When("git ignores a named path", func() {
		It("says that it left the file out, at the path that was asked for, also when a folder above is what is ignored", func() {
			tree := ignoreTree(map[string]string{".gitignore": "build/\n.github/copilot-instructions.md\n"}, "build/CLAUDE.md", ".github/copilot-instructions.md")

			report := scopedTo(tree, "build/CLAUDE.md", ".github/copilot-instructions.md")

			expectNotices(report,
				notice(noshow.NoticeIgnoredAgentFile, ".github/copilot-instructions.md", false, noshow.NoticeDetail{}),
				notice(noshow.NoticeIgnoredAgentFile, "build/CLAUDE.md", false, noshow.NoticeDetail{}))
		})

		It("checks one that an agent loads by its name all the same", func() {
			tree := fstest.MapFS{".gitignore": gitignore("CLAUDE.local.md\n"), "CLAUDE.local.md": file("@gone.md\n")}

			report := scopedTo(tree, "CLAUDE.local.md")

			Expect(foundIn(report)).To(Equal([]foundAt{{malformed, "CLAUDE.local.md", "gone.md"}}))
			expectNotices(report, notice(noshow.NoticeIgnoredAgentFile, "CLAUDE.local.md", false, noshow.NoticeDetail{HarnessLoads: true}))
		})
	})

	When("a limit is reached (PR 1404's review, N3)", func() {
		It("stops above a path deeper than max_depth, as the walk does", func() {
			tree := fstest.MapFS{"a/b/CLAUDE.md": file("@gone.md\n")}

			report := runOnce(noshow.Input{FS: tree, Paths: []string{"a/b/CLAUDE.md"}, Limits: noshow.Limits{MaxDepth: 1}})

			expectNotices(report, limitReached("a/b", "max_depth", 1))
			Expect(report.Findings).To(BeEmpty())
		})

		It("looks at no more paths than max_entries", func() {
			tree := fstest.MapFS{"a/CLAUDE.md": file(""), "b/CLAUDE.md": file("")}

			report := runOnce(noshow.Input{FS: tree, Paths: []string{"a/CLAUDE.md", "b/CLAUDE.md"}, Limits: noshow.Limits{MaxEntries: 1}})

			expectNotices(report, limitReached("b", "max_entries", 1))
			Expect(report.Facts.AgentFiles).To(Equal([]string{"a/CLAUDE.md"}))
		})
	})

	When("a named file holds an import (consensus panel round 28, Q1)", func() {
		DescribeTable("decides it as a full run does where Claude Code surely loads the file", func(tree fstest.MapFS, path string, want ...foundAt) {
			full := runOnce(noshow.Input{FS: tree})
			report := scopedTo(tree, path)

			Expect(foundIn(report)).To(ConsistOf(want))
			Expect(foundIn(full)).To(ContainElements(want))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Notices).To(BeEmpty())
		},
			Entry("the root's CLAUDE.md", fstest.MapFS{"CLAUDE.md": file("@gone.md\n")}, "CLAUDE.md", foundAt{malformed, "CLAUDE.md", "gone.md"}),
			Entry("a nested one", fstest.MapFS{"CLAUDE.md": file(""), "a/CLAUDE.md": file("@x.md\n"), "a/x.md": file(""), "a/b/CLAUDE.md": file("@gone.md\n")},
				"a/b/CLAUDE.md", foundAt{malformed, "a/b/CLAUDE.md", "gone.md"}),
			Entry("a rule", fstest.MapFS{".claude/rules/a.md": file("@gone.md\n"), ".claude/rules/deep/b.md": file("@a.md")}, ".claude/rules/a.md", foundAt{malformed, ".claude/rules/a.md", "gone.md"}),
			Entry("an AGENTS.md that nothing stands in for", fstest.MapFS{"AGENTS.md": file("@gone.md\n")}, "AGENTS.md", foundAt{malformed, "AGENTS.md", "gone.md"}),
			Entry("an AGENTS.md that the CLAUDE.md in its place imports", fstest.MapFS{"CLAUDE.md": file("@AGENTS.md\n"), "AGENTS.md": file("@gone.md\n")},
				"AGENTS.md", foundAt{malformed, "AGENTS.md", "gone.md"}),
			Entry("an AGENTS.md that a rule of the root imports although CLAUDE.md stands in for it", fstest.MapFS{
				"CLAUDE.md": file("x"), "p/AGENTS.md": file("@gone.md\n"), ".claude/rules/r.md": file("@../../p/AGENTS.md\n"),
			}, "p/AGENTS.md", foundAt{malformed, "p/AGENTS.md", "gone.md"}),
			Entry("a page that CLAUDE.md imports", fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("@b.md @gone.md\n"), "docs/b.md": file("")},
				"docs/a.md", foundAt{malformed, "docs/a.md", "gone.md"}),
			Entry("a command that CLAUDE.md imports", fstest.MapFS{"CLAUDE.md": file("@.claude/commands/c.md\n"), ".claude/commands/c.md": file("Read @docs/a.md\n"), "docs/a.md": file("")},
				".claude/commands/c.md", foundAt{malformed, ".claude/commands/c.md", "docs/a.md"}),
			Entry("a skill that a memory file of a folder on the way to it imports", fstest.MapFS{
				"p/CLAUDE.md": file("@.claude/skills/s/SKILL.md\n"), "p/.claude/skills/s/SKILL.md": file("Read @docs/a.md\n"), "docs/a.md": file(""),
			}, "p/.claude/skills/s/SKILL.md", foundAt{malformed, "p/.claude/skills/s/SKILL.md", "docs/a.md"}),
			Entry("a CLAUDE.local.md that imports what CLAUDE.md does, which is no problem (consensus panel round 30, Q2)", fstest.MapFS{
				"CLAUDE.md": file("@AGENTS.md\n"), "CLAUDE.local.md": file("@AGENTS.md\n"), "AGENTS.md": file("x"),
			}, "CLAUDE.local.md"),
			Entry("one whose imports are all there", fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("@gone.md\n")}, "CLAUDE.md"),
			Entry("a document that a named CLAUDE.md imports is not named itself", fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("@gone.md\n")}, "CLAUDE.md"),
		)

		It("does not say that of a file it was not asked about", func() {
			tree := fstest.MapFS{"a/CLAUDE.md": file("@gone.md\n"), "a/b/CLAUDE.md": file("@gone.md\n"), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/a/CLAUDE.md"]}`)}

			expectNotices(scopedTo(tree, "a/b/CLAUDE.md"))
		})

		It("finds nothing where claudeMdExcludes keeps the file from loading, and says so", func() {
			tree := fstest.MapFS{"a/CLAUDE.md": file("@gone.md\n"), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/a/CLAUDE.md"]}`)}

			report := scopedTo(tree, "a/CLAUDE.md")

			Expect(report.Findings).To(BeEmpty())
			expectNotices(report, notice(noshow.NoticeExcludedAgentFile, "a/CLAUDE.md", false, noshow.NoticeDetail{}))
		})

		DescribeTable("gives no finding, names the rules and advises a full run, where deciding takes the whole tree (consensus round 32, Q2)", func(tree fstest.MapFS, path string, want noshow.Notice) {
			report := scopedTo(tree, path)

			Expect(report.Findings).To(BeEmpty())
			expectNotices(report, want)
			Expect(report.Complete).To(BeTrue())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		},
			Entry("a document with a broken import", fstest.MapFS{"docs/a.md": file("@gone.md\n")}, "docs/a.md", undecided("docs/a.md", "load_status", malformed, tooDeep)),
			Entry("a document whose import is there", fstest.MapFS{"docs/a.md": file("@b.md\n"), "docs/b.md": file("")}, "docs/a.md", undecided("docs/a.md", "load_status", shadowed, tooDeep)),
			Entry("an AGENTS.md beside a CLAUDE.md that does not import it", fstest.MapFS{"CLAUDE.md": file("x"), "AGENTS.md": file("@gone.md\n")},
				"AGENTS.md", undecided("AGENTS.md", "load_status", malformed, tooDeep)),
			Entry("a rule that CLAUDE.md reaches at the fourth hop first", fstest.MapFS{
				"CLAUDE.md": file("@a.md\n"), "a.md": file("@b.md\n"), "b.md": file("@c.md\n"), "c.md": file("@.claude/rules/x.md\n"), ".claude/rules/x.md": file("@../../ok.md\n"), "ok.md": file(""),
			}, ".claude/rules/x.md", undecided(".claude/rules/x.md", "load_status", shadowed, tooDeep)),
			Entry("an AGENTS.md that imports a file which Claude Code took for read with one that it does not load", fstest.MapFS{
				"p/CLAUDE.md": file("x"), "p/AGENTS.md": file("@a.md"), "p/a.md": file("x"), "p/q/AGENTS.md": file("@../a.md"),
			}, "p/q/AGENTS.md", undecided("p/q/AGENTS.md", "load_status", shadowed, tooDeep)),
			Entry("a file that git ignores, which an import may lead to all the same", fstest.MapFS{".gitignore": gitignore("out\n"), "out/a.md": file("@gone.md\n")},
				"out/a.md", undecided("out/a.md", "load_status", malformed, tooDeep)),
		)

		It("gives the finding for an import that starts with @/ either way, and says that a full run may word it for a path alias", func() {
			tree := fstest.MapFS{"CLAUDE.md": file("x\nRead @/ui/b.tsx first\n")}
			without := runOnce(noshow.Input{FS: tree})
			tree["src/ui/b.tsx"] = file("")
			with := runOnce(noshow.Input{FS: tree})

			report := scopedTo(tree, "CLAUDE.md")

			Expect(foundIn(with)).To(Equal([]foundAt{{external, "CLAUDE.md", "/ui/b.tsx"}}))
			Expect(findingsAt(report, []string{"CLAUDE.md"})).To(Equal(findingsAt(without, []string{"CLAUDE.md"})))
			expectNotices(report, undecidedAt("CLAUDE.md", 2, 6, external))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		})

		It("leaves a file first met at the last level open, since a memory file elsewhere may load what it imports", func() {
			tree := fstest.MapFS{
				"CLAUDE.md": file("@a.md\n"), "a.md": file("@b.md\n"), "b.md": file("@c.md\n"), "c.md": file("@.claude/rules/x.md\n"),
				".claude/rules/x.md": file("@../../ok.md\n"), "ok.md": file(""),
			}
			Expect(foundIn(runOnce(noshow.Input{FS: tree}))).To(ContainElement(foundAt{tooDeep, ".claude/rules/x.md", "../../ok.md"}))

			tree["p/CLAUDE.md"] = file("@../ok.md\n")

			Expect(foundIn(runOnce(noshow.Input{FS: tree}))).NotTo(ContainElement(foundAt{tooDeep, ".claude/rules/x.md", "../../ok.md"}))
			report := scopedTo(tree, ".claude/rules/x.md")
			Expect(report.Findings).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		})

		It("is incomplete all the same where it cannot read what would decide", func() {
			tree := fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("@gone.md\n")}

			report := scopedTo(refusing(tree, "open:CLAUDE.md"), "docs/a.md")

			Expect(report.Complete).To(BeFalse())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		})

		It("says of a command that no memory file it read imports when that would matter (consensus panel round 30, Q1)", func() {
			tree := fstest.MapFS{"CLAUDE.md": file("x"), ".claude/commands/c.md": file("Read @docs/a.md\n"), "docs/a.md": file("")}

			report := scopedTo(tree, ".claude/commands/c.md")

			Expect(report.Findings).To(BeEmpty())
			expectNotices(report, undecidedCommand(".claude/commands/c.md", malformed, tooDeep))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		})

		It("needs no full run to tell a path alias when it was given the file that the alias names", func() {
			tree := fstest.MapFS{"CLAUDE.md": file("@/docs/a.md\n"), "docs/a.md": file("")}

			report := scopedTo(tree, "CLAUDE.md", "docs/a.md")

			Expect(findingsAt(report, []string{"CLAUDE.md"})).To(Equal(findingsAt(runOnce(noshow.Input{FS: tree}), []string{"CLAUDE.md"})))
			Expect(report.Findings).To(HaveLen(1))
			expectNotices(report)
		})

		It("does the same for a mention that may be a path alias, beside what it says of the same text as an import", func() {
			report := scopedTo(fstest.MapFS{".claude/commands/a.md": file("see @/ui/b.tsx\n")}, ".claude/commands/a.md")

			Expect(report.Findings).To(BeEmpty())
			expectNotices(report,
				undecidedCommand(".claude/commands/a.md", external),
				undecidedAt(".claude/commands/a.md", 1, 5, mention))
		})
	})

	When("a link leads to a file", func() {
		linked := func() fstest.MapFS {
			return fstest.MapFS{"AGENTS.md": file("[a](gone.md)\n"), "CLAUDE.md": link("AGENTS.md"), "docs/x.md": file("")}
		}

		It("gives exactly what a full run does when the link is named", func() {
			full := runOnce(noshow.Input{FS: linked()})

			Expect(scopedTo(linked(), "CLAUDE.md").Findings).To(Equal(full.Findings))
		})

		It("gives the finding at the named file, without the paths it did not see, when the file is", func() {
			tree := fstest.MapFS{"AGENTS.md": file("[a](gone.md)\n"), "p/CLAUDE.md": link("../AGENTS.md")}

			report := scopedTo(tree, "AGENTS.md")

			Expect(foundIn(report)).To(Equal([]foundAt{{broken, "AGENTS.md", "gone.md"}}))
			Expect(report.Findings[0].RelatedLocations).To(BeEmpty())
		})

		It("checks the file itself when the path runs through a link to a folder that it lies in", func() {
			tree := fstest.MapFS{"CLAUDE.md": file("[a](gone.md)\n"), "sub/up": link("..")}

			report := scopedTo(tree, "sub/up/CLAUDE.md")

			Expect(foundIn(report)).To(Equal([]foundAt{{broken, "CLAUDE.md", "gone.md"}}))
			expectNotices(report, notice(noshow.NoticeSymlinkCycle, "sub/up", false, noshow.NoticeDetail{}))
		})

		It("reports a link out of the repository as a full run does", func() {
			report := scopedTo(fstest.MapFS{"CLAUDE.md": link("/etc/x.md")}, "CLAUDE.md")

			expectNotices(report, notice(noshow.NoticeSymlinkOutsideRoot, "CLAUDE.md", true, noshow.NoticeDetail{Reason: noshow.ReasonAbsolute, HarnessLoads: true}))
		})
	})

	It("takes a command for none where its folder holds a SKILL.md", func() {
		tree := fstest.MapFS{".claude/commands/d/SKILL.md": file("x"), ".claude/commands/d/a.md": file("see @docs/gone.md\n"), ".claude/commands/b.md": file("see @docs/gone.md\n")}

		Expect(scopedTo(tree, ".claude/commands/d/a.md").Findings).To(BeEmpty())
		Expect(foundIn(scopedTo(tree, ".claude/commands/b.md"))).To(Equal([]foundAt{{mention, ".claude/commands/b.md", "docs/gone.md"}}))
	})

	It("still says what it was to cover when the caller's context has ended", func() {
		report, err := noshow.Run(cancelledContext(), noshow.Input{FS: fstest.MapFS{"CLAUDE.md": file("@gone.md\n")}, Paths: []string{"CLAUDE.md"}})

		Expect(err).To(MatchError(context.Canceled))
		Expect(report.Scope.Paths).To(Equal([]string{"CLAUDE.md"}))
		Expect(report.Complete).To(BeFalse())
	})

	It("gives the same report for one overlay from many goroutines", func() {
		pending := overlay(fstest.MapFS{"AGENTS.md": file("")}, map[string][]byte{"CLAUDE.md": []byte("@gone.md\n")}, []string{"AGENTS.md"})
		reports := make([]noshow.Report, 8)
		var runs sync.WaitGroup
		for i := range reports {
			runs.Go(func() {
				reports[i], _ = noshow.Run(context.Background(), noshow.Input{FS: pending, Paths: []string{"CLAUDE.md"}})
			})
		}
		runs.Wait()

		Expect(foundIn(reports[0])).To(Equal([]foundAt{{malformed, "CLAUDE.md", "gone.md"}}))
		Expect(reports).To(HaveEach(Equal(reports[0])))
	})

	It("checks an edit before it is written (AC-11.4)", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("fine\n"), "docs/a.md": file("")}

		report := scopedTo(overlay(tree, map[string][]byte{"CLAUDE.md": []byte("@docs/a.md @docs/b.md\n")}, []string{"docs/a.md"}), "CLAUDE.md")

		Expect(foundIn(report)).To(ConsistOf(foundAt{malformed, "CLAUDE.md", "docs/a.md"}, foundAt{malformed, "CLAUDE.md", "docs/b.md"}))
		Expect(report.Inputs.Overlay).To(BeTrue())
	})
})

var _ = Describe("What a scoped run reads (AC-11.1)", func() {
	DescribeTable("is the named paths, the .gitignore files above them, their targets and what decides those, and nothing else",
		func(tree fstest.MapFS, paths []string, opened, listed []string) {
			tree["unread/CLAUDE.md"], tree["unread/.gitignore"] = file("@x.md\n"), gitignore("*\n")
			recorded := &recordingFS{tree: tree}

			scopedTo(recorded, paths...)

			Expect(recorded.opened()).To(ConsistOf(opened))
			Expect(recorded.listed()).To(ConsistOf(listed))
			Expect(recorded.accessed).NotTo(ContainElement(HavePrefix("unread")))
		},
		Entry("a file that names nothing", fstest.MapFS{".gitignore": gitignore(""), "docs/.gitignore": gitignore(""), "docs/a.md": file("x")}, []string{"docs/a.md"},
			[]string{".gitignore", "docs/.gitignore", "docs/a.md"}, nil),
		Entry("a CLAUDE.md with a link that is there, which is not opened", fstest.MapFS{"CLAUDE.md": file("[a](docs/a.md)\n"), "docs/a.md": file("")}, []string{"CLAUDE.md"},
			[]string{"CLAUDE.md"}, nil),
		Entry("a missing target, whose .gitignore files and .gitmodules may excuse it", fstest.MapFS{
			"AGENTS.md": file("[a](out/gone.md)\n"), "out/.gitignore": gitignore("*.log\n"), ".gitmodules": file(""),
		}, []string{"AGENTS.md"}, []string{"AGENTS.md", "out/.gitignore", ".gitmodules"}, nil),
		Entry("a CLAUDE.md with an import, what that leads to, and the settings", fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("@b.md\n"), "docs/b.md": file("@c.md\n"), ".claude/settings.json": file("{}")},
			[]string{"CLAUDE.md"}, []string{"CLAUDE.md", "docs/a.md", "docs/b.md", ".claude/settings.json"}, nil),
		Entry("an instruction file of Copilot, for which the settings of Claude Code do not count", fstest.MapFS{".github/copilot-instructions.md": file("x"), ".claude/settings.json": file("{}")},
			[]string{".github/copilot-instructions.md"}, []string{".github/copilot-instructions.md"}, nil),
		Entry("a CLAUDE.md in a .claude folder, and not the rules that come after it", fstest.MapFS{
			"p/.claude/CLAUDE.md": file("@../x.md"), "p/x.md": file(""), "p/CLAUDE.md": file("x"), "p/.claude/rules/r.md": file("r"), "CLAUDE.md": file("x"), ".claude/rules/r.md": file("r"),
		}, []string{"p/.claude/CLAUDE.md"}, []string{"p/.claude/CLAUDE.md", "p/x.md", "p/CLAUDE.md"}, nil),
		Entry("the CLAUDE.md of the root, and not its rules", fstest.MapFS{"CLAUDE.md": file("@x.md"), "x.md": file(""), ".claude/rules/r.md": file("r"), "CLAUDE.local.md": file("x")},
			[]string{"CLAUDE.md"}, []string{"CLAUDE.md", "x.md"}, nil),
		Entry("a nested CLAUDE.md with no import, for which nothing else is looked at", fstest.MapFS{"a/b/CLAUDE.md": file("x"), "a/CLAUDE.md": file("@x.md")},
			[]string{"a/b/CLAUDE.md"}, []string{"a/b/CLAUDE.md"}, nil),
		Entry("one with an import, and the memory files of the folders above", fstest.MapFS{
			"CLAUDE.md": file("@root.md"), "a/b/CLAUDE.md": file("@y.md"), "a/b/y.md": file(""), "a/CLAUDE.md": file("@x.md"), "a/x.md": file(""), "a/.claude/rules/r.md": file("r"),
		}, []string{"a/b/CLAUDE.md"}, []string{"a/b/CLAUDE.md", "a/b/y.md", "a/CLAUDE.md", "a/x.md", "a/.claude/rules/r.md"}, []string{"a/.claude/rules"}),
		Entry("an AGENTS.md with an import, and what stands in for it", fstest.MapFS{"AGENTS.md": file("@x.md"), "x.md": file(""), "CLAUDE.md": file("@AGENTS.md")},
			[]string{"AGENTS.md"}, []string{"AGENTS.md", "CLAUDE.md", "x.md"}, nil),
		Entry("an AGENTS.md of a package, and what may stand in for it or import it in each folder above", fstest.MapFS{
			"p/AGENTS.md": file("@x.md"), "p/x.md": file(""), "AGENTS.md": file(""), ".claude/rules/r.md": file("r"), "p/.claude/rules/s.md": file("s"),
		}, []string{"p/AGENTS.md"}, []string{"p/AGENTS.md", "p/x.md", "AGENTS.md", ".claude/rules/r.md", "p/.claude/rules/s.md"}, []string{".claude/rules", "p/.claude/rules"}),
		Entry("a command with a mention, and the files that a session loads by itself", fstest.MapFS{
			".claude/commands/a.md": file("@docs/b.md"), "docs/b.md": file(""), "CLAUDE.md": file("@c.md"), "c.md": file(""), ".claude/rules/r.md": file("r"),
		}, []string{".claude/commands/a.md"}, []string{".claude/commands/a.md", "CLAUDE.md", "c.md", ".claude/rules/r.md"}, []string{".claude/commands", ".claude/rules"}),
		Entry("a page with an import, and the files that a session loads by itself", fstest.MapFS{
			"docs/a.md": file("@b.md"), "docs/b.md": file(""), "CLAUDE.md": file("@c.md"), "c.md": file(""), "docs/CLAUDE.md": file("x"), ".claude/rules/r.md": file("r"),
		}, []string{"docs/a.md"}, []string{"docs/a.md", "docs/b.md", "CLAUDE.md", "c.md", "docs/CLAUDE.md", ".claude/rules/r.md"}, []string{".claude/rules"}),
		Entry("a skill that mentions a command, whose folder is listed", fstest.MapFS{".claude/skills/s/SKILL.md": file("see @../../commands/a.md"), ".claude/commands/a.md": file("x")},
			[]string{".claude/skills/s/SKILL.md"}, []string{".claude/skills/s/SKILL.md", ".claude/commands/a.md"}, []string{".claude/commands"}),
		Entry("a command, whose folder is listed", fstest.MapFS{".claude/commands/a.md": file("x")}, []string{".claude/commands/a.md"},
			[]string{".claude/commands/a.md"}, []string{".claude/commands"}),
	)

	DescribeTable("looks for a link at each of the few places where agents look, and nowhere else (consensus round 33, Q1)", func(path string, places ...string) {
		for name, tree := range map[string]fstest.MapFS{
			"with nothing at those places": {path: file("x")},
			"in a repository full of files": {
				path: file("x"), "CLAUDE.md": file("x"), ".github/copilot-instructions.md": file("x"), ".claude/skills/x/SKILL.md": file("x"), ".claude/skills/y/SKILL.md": file("x"),
				".claude/rules/a.md": file("x"), ".claude/rules/b/c.md": file("x"), ".claude/commands/a.md": file("x"), "lib/y/SKILL.md": file("x"),
			},
		} {
			recorded := &recordingFS{tree: tree}

			scopedTo(recorded, path)

			looked := slices.Compact(slices.Sorted(slices.Values(recorded.accessed)))
			looked = slices.DeleteFunc(looked, func(at string) bool {
				return at == "." || at == path || strings.HasPrefix(path, at+"/") || strings.HasSuffix(at, ".gitignore")
			})
			Expect(looked).To(HaveEach(BeElementOf(places)), name)
			Expect(len(recorded.accessed)).To(BeNumerically("<=", 24), name)
			Expect(recorded.opened()).To(ConsistOf(path), name)
			Expect(recorded.listed()).To(BeEmpty(), name)
		}
	},
		Entry("for a skill", "lib/x/SKILL.md", "CLAUDE.md", ".github", ".github/copilot-instructions.md", ".claude", ".claude/skills", ".claude/skills/x", ".claude/skills/x/SKILL.md", ".claude/rules", ".claude/commands"),
		Entry("for a page", "docs/a.md", "CLAUDE.md", ".github", ".github/copilot-instructions.md", ".claude", ".claude/rules", ".claude/commands"),
		Entry("for a source file, which no folder of rules or commands takes", "src/a.go", "CLAUDE.md", ".github", ".github/copilot-instructions.md"),
	)

	It("looks at the root once, to tell a wrong folder from a file that is gone", func() {
		recorded := &recordingFS{tree: fstest.MapFS{"docs/a.md": file("x")}}

		scopedTo(recorded, "docs/a.md", "gone.md", "docs/none.md")

		atRoot := slices.DeleteFunc(slices.Clone(recorded.accessed), func(at string) bool { return at != "." })
		Expect(atRoot).To(HaveLen(1))
	})
})
