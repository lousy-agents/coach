package doctor_test

import (
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	// undecidedImport and undecidedLink are what a finding says where the run could not find out whether git ignores a path.
	undecidedImport = "Doctor could not tell whether git ignores the file, and a notice in this report says why."
	undecidedLink   = "Doctor could not tell whether git ignores the link or what it leads to, and a notice in this report says why."
	// unseenWay is what one says of an import past the last hop where the run did not see everything that Claude Code loads.
	unseenWay = "Doctor did not see everything that Claude Code loads, and a notice in this report says why, so a shorter way to this file may be there."
	// unseenLoad is what one says of an import with text right after its path there.
	unseenLoad = "Doctor did not see everything that Claude Code loads, and a notice in this report says why, so something else may load what it names all the same."
)

var saysGitIgnores = regexp.MustCompile(`that git ignores|Git ignores`)

// everyLimit runs check for in with each max_ignore_steps from 1 to one less than what the whole run takes.
func everyLimit(in doctor.Input, check func(limit int, report doctor.Report)) {
	GinkgoHelper()
	steps := ignoreStepsOf(in)
	Expect(steps).To(BeNumerically(">", 1))
	for limit := 1; limit < steps; limit++ {
		in.Limits.MaxIgnoreSteps = limit
		check(limit, runOnce(in))
	}
}

func expectIgnoreStepsCut(limit int, report doctor.Report) {
	GinkgoHelper()
	Expect(report.Complete).To(BeFalse(), "limit %d", limit)
	cuts := slices.DeleteFunc(slices.Clone(report.Notices), func(n doctor.Notice) bool { return n.Detail.Limit != "max_ignore_steps" })
	Expect(cuts).To(HaveLen(1), "limit %d", limit)
}

var _ = Describe("A run that max_ignore_steps cut short (review of PR 1514)", func() {
	ignoreFile := gitignore("one\ntwo\n")

	It("does not block for an import in an AGENTS.md that Claude Code never loads, whichever step the limit stops at (M1)", func() {
		tree := fstest.MapFS{
			".gitignore": ignoreFile, "sub/AGENTS.md": file("@gone.md\n@a\\b.md\n"), "sub/CLAUDE.md": file("text\n"), "sub/a/b.md": {},
		}

		for _, paths := range [][]string{nil, {"sub/AGENTS.md"}} {
			everyLimit(doctor.Input{FS: tree, Paths: paths}, func(limit int, report doctor.Report) {
				expectIgnoreStepsCut(limit, report)
				Expect(report.Findings).To(BeEmpty(), "limit %d, paths %q", limit, paths)
			})
		}
	})

	DescribeTable("says that it could not tell whether git ignores a missing file, never that git does (M2)", func(tree fstest.MapFS, limit int, want string) {
		tree[".gitignore"] = ignoreFile

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: limit}})

		Expect(report.Findings).To(ConsistOf(And(
			HaveField("Blocking", BeFalse()), HaveField("Problem", ContainSubstring(want)), HaveField("Problem", Not(MatchRegexp(saysGitIgnores.String()))),
			HaveField("Remediation", ContainSubstring("git check-ignore")),
		)))
		expectIgnoreStepsCut(limit, report)
	},
		Entry("an import", fstest.MapFS{"CLAUDE.md": file("@docs/gone.md\n"), "docs/a.md": {}}, 8, undecidedImport),
		Entry("an import with a mark after it", fstest.MapFS{"CLAUDE.md": file("@docs/gone.md。\n"), "docs/a.md": {}}, 8, undecidedImport),
		Entry("a link that the walk admitted", fstest.MapFS{"CLAUDE.md": link("gone.md")}, 4, undecidedLink),
		Entry("a link that may lead to a folder", fstest.MapFS{".claude/rules": link("../gone")}, 6, undecidedLink),
	)

	It("tells an agent to put a space after the path of an import with a mark after it too", func() {
		tree := fstest.MapFS{".gitignore": ignoreFile, "CLAUDE.md": file("@docs/gone.md。\n"), "docs/a.md": {}}

		Expect(runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreSteps: 8}}).Findings).To(ConsistOf(
			HaveField("Remediation", And(ContainSubstring("git check-ignore"), ContainSubstring("Put a space right after the path too"))),
		))
	})

	DescribeTable("tells an agent that has to fix an import past the last hop to do so, whether or not git ignores the file", func(imported string) {
		tree := fstest.MapFS{".gitignore": ignoreFile, "CLAUDE.md": file("@1.md\n"), "1.md": file("@2.md\n"), "2.md": file("@3.md\n"), "3.md": file("@4.md\n"), "4.md": file(imported + "\n")}
		late := func(in doctor.Input) doctor.Finding {
			GinkgoHelper()
			in.FS = tree
			found := findingsOf(runOnce(in), "doctor/too-deep-claude-import")
			Expect(found).To(HaveLen(1))
			return found[0]
		}

		cut := late(doctor.Input{Limits: doctor.Limits{MaxIgnoreSteps: 12}})

		Expect(cut.Remediation).To(Equal(late(doctor.Input{}).Remediation))
	},
		Entry("as written", "@gone.md"),
		Entry("with a mark after it", "@gone.md。"),
	)

	DescribeTable("does not block for the script of a hook, whichever step the limit stops at, and says to remove the hook with the link", func(paths []string) {
		tree := fstest.MapFS{".gitignore": ignoreFile, ".claude/hooks/guard.sh": link("gone.sh"), ".claude/settings.json": hookSettings("bash .claude/hooks/guard.sh")}
		in, unsure := doctor.Input{FS: tree, Paths: paths}, 0
		check := func(report doctor.Report) {
			GinkgoHelper()
			for _, finding := range findingsOf(report, "doctor/dangling-agent-link") {
				Expect(finding.Blocking).To(BeFalse())
				Expect(finding.Problem).To(And(ContainSubstring("loads no hook script"), ContainSubstring(undecidedLink)))
				Expect(finding.Remediation).To(ContainSubstring("If that is gone for good, remove the link and the hook that uses it."))
				unsure++
			}
		}
		Expect(findingsOf(runOnce(in), "doctor/dangling-agent-link")).To(ConsistOf(HaveField("Blocking", BeTrue())))

		everyLimit(in, func(limit int, report doctor.Report) {
			expectIgnoreStepsCut(limit, report)
			check(report)
		})
		Expect(unsure).To(BeNumerically(">", 1))
	},
		Entry("in a full run", nil),
		Entry("in a check of the script", []string{".claude/hooks/guard.sh"}),
	)

	It("does not block for a link to a missing folder, whichever step the limit stops at, nor says that git ignores it", func() {
		tree := fstest.MapFS{".gitignore": ignoreFile, ".claude/rules": link("../docs/gone"), "docs/a.md": {}}

		everyLimit(doctor.Input{FS: tree}, func(limit int, report doctor.Report) {
			for _, finding := range findingsOf(report, "doctor/dangling-agent-link") {
				Expect(finding.Blocking).To(BeFalse(), "limit %d", limit)
				Expect(finding.Problem).To(ContainSubstring(undecidedLink), "limit %d", limit)
			}
		})
	})

	It("does not block for an import past the last hop, since a file it did not see may lead there by a shorter way, whichever limit stops it (round 2, M1)", func() {
		tree := fstest.MapFS{
			".gitignore": ignoreFile, "CLAUDE.md": file("@1.md\n"), "1.md": file("@2.md\n"), "2.md": file("@3.md\n"), "3.md": file("@4.md\n"),
			"4.md": file("@5.md\n"), "5.md": file("text\n"), "zz/CLAUDE.md": file("@../4.md\n"),
		}
		in, unsure := doctor.Input{FS: tree}, 0
		Expect(runOnce(in).Findings).To(BeEmpty())
		check := func(report doctor.Report) {
			GinkgoHelper()
			for _, finding := range report.Findings {
				Expect(finding).To(And(HaveField("RuleID", "doctor/too-deep-claude-import"), HaveField("Blocking", BeFalse()), HaveField("Problem", ContainSubstring(unseenWay)), HaveField("Remediation", ContainSubstring("raise the limit"))))
				unsure++
			}
		}

		everyLimit(in, func(limit int, report doctor.Report) {
			expectIgnoreStepsCut(limit, report)
			check(report)
		})
		for entries := 1; entries < 9; entries++ {
			in.Limits = doctor.Limits{MaxEntries: entries}
			check(runOnce(in))
		}
		in.Limits = doctor.Limits{MaxIgnoreBytes: 1}
		check(runOnce(in))
		Expect(unsure).To(BeNumerically(">", 5))
	})

	DescribeTable("does not block for a path with other text right after it, since a file it did not see may load what that names (round 3, MM1)", func(text string) {
		tree := fstest.MapFS{
			".gitignore": ignoreFile, "CLAUDE.md": file(text + "\n"), "docs/a.md": file("text\n"), "docs/b.md": file("text\n"),
			"zz/CLAUDE.md": file("@../docs/a.md\n@../docs/b.md\n"),
		}
		in, unsure := doctor.Input{FS: tree}, 0
		Expect(runOnce(in).Findings).To(ConsistOf(And(HaveField("Blocking", BeFalse()), HaveField("Problem", ContainSubstring("loaded all the same")))))
		check := func(report doctor.Report) {
			GinkgoHelper()
			for _, finding := range report.Findings {
				Expect(finding.Blocking).To(BeFalse())
				if strings.Contains(finding.Problem, unseenLoad) {
					Expect(finding.Severity).To(Equal(doctor.SeverityMedium))
					Expect(finding.Confidence).To(Equal(doctor.ConfidenceMedium))
					Expect(finding.Remediation).To(And(ContainSubstring("raise the limit"), ContainSubstring("run doctor again"), ContainSubstring("leave out its @")))
					unsure++
				}
			}
		}

		everyLimit(in, func(limit int, report doctor.Report) {
			expectIgnoreStepsCut(limit, report)
			check(report)
		})
		for entries := 1; entries < 8; entries++ {
			in.Limits = doctor.Limits{MaxEntries: entries}
			check(runOnce(in))
		}
		in.Limits = doctor.Limits{MaxIgnoreBytes: 1}
		check(runOnce(in))
		in = doctor.Input{FS: failingPathsFS{tree, map[string]error{"open:zz/CLAUDE.md": fs.ErrPermission}}}
		check(runOnce(in))
		Expect(unsure).To(BeNumerically(">", 5))
	},
		Entry("a letter", "See @docs/a.md's rules"),
		Entry("a footnote's mark", "See @docs/a.md[^1]"),
		Entry("another path", "See @docs/a.md+@docs/b.md"),
	)

	It("still blocks for a path with other text right after it when no limit cut the run", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("See @docs/a.md's rules\n"), "docs/a.md": file("text\n")}

		Expect(runOnce(doctor.Input{FS: tree}).Findings).To(ConsistOf(HaveField("Blocking", BeTrue())))
	})

	It("is as sure as a whole run that something loads the file, when it saw what does", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("See @docs/a.md's rules\n@docs/a.md\n"), "docs/a.md": file("text\n"), "zz/CLAUDE.md": file("text\n")}
		cut := runOnce(doctor.Input{FS: failingPathsFS{tree, map[string]error{"open:zz/CLAUDE.md": fs.ErrPermission}}})

		Expect(cut.Complete).To(BeFalse())
		Expect(cut.Findings).To(Equal(runOnce(doctor.Input{FS: tree}).Findings))
	})

	It("still blocks for a missing file and for a path written from the root, whatever it did not see", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@gone.md\n"), "sub/CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("text\n"), "zz/CLAUDE.md": file("text\n")}
		in := doctor.Input{FS: failingPathsFS{tree, map[string]error{"open:zz/CLAUDE.md": fs.ErrPermission}}}

		Expect(runOnce(in).Findings).To(And(HaveLen(2), HaveEach(HaveField("Blocking", BeTrue()))))
	})

	DescribeTable("does not block for a command's mention of a file beside it, which may be a command too (M3)", func(paths []string) {
		tree := fstest.MapFS{".gitignore": ignoreFile, ".claude/commands/a.md": file("@x.md\n"), ".claude/commands/x.md": file("hi\n")}
		in := doctor.Input{FS: tree, Paths: paths}

		everyLimit(in, func(limit int, report doctor.Report) {
			expectIgnoreStepsCut(limit, report)
			Expect(report.Findings).NotTo(ContainElement(HaveField("Blocking", BeTrue())), "limit %d", limit)
		})
		for entries := 1; entries < 6; entries++ {
			in.Limits = doctor.Limits{MaxEntries: entries}
			Expect(runOnce(in).Findings).NotTo(ContainElement(HaveField("Blocking", BeTrue())), "max_entries %d", entries)
		}
	},
		Entry("in a full run", nil),
		Entry("in a check of the command", []string{".claude/commands/a.md"}),
	)

	DescribeTable("says of a mention of a file beside a command that the file may be a command too, not that it is missing (round 2, M2)", func(mention, beside string) {
		tree := fstest.MapFS{".gitignore": ignoreFile, ".claude/commands/a.md": file(mention + "\n"), beside: file("hi\n"), "zz.md": file("text\n")}

		Expect(findingsOf(runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEntries: 5}}), "doctor/broken-claude-mention")).To(ConsistOf(And(
			HaveField("Blocking", BeFalse()), HaveField("Severity", doctor.SeverityMedium), HaveField("Problem", Not(ContainSubstring("not in the repository"))),
			HaveField("Problem", ContainSubstring("names a file from the folder of this command or skill")),
			HaveField("Problem", ContainSubstring("Doctor did not see every command and skill")), HaveField("Remediation", ContainSubstring("write it from the repository's root")),
		)))
	},
		Entry("in its folder", "@x.txt", ".claude/commands/x.txt"),
		Entry("in the folder above", "@../x.txt", ".claude/x.txt"),
	)

	It("still blocks for a mention of a file beside a command when no limit cut the run", func() {
		tree := fstest.MapFS{".gitignore": ignoreFile, ".claude/commands/a.md": file("@x.txt\n"), ".claude/commands/x.txt": file("hi\n")}

		Expect(findingsOf(runOnce(doctor.Input{FS: tree}), "doctor/broken-claude-mention")).To(ConsistOf(HaveField("Blocking", BeTrue())))
	})

	It("is never complete, though nothing but a broken link asked what git ignores (M6)", func() {
		for _, target := range []string{"docs/lost.md", "docs/deep/er/lost.md", "docs/lost.md#setup"} {
			tree := fstest.MapFS{".gitignore": ignoreFile, "CLAUDE.md": file("[a](" + target + ")\n"), "docs/deep/a.md": {}}
			walked := 0
			everyLimit(doctor.Input{FS: tree}, func(limit int, report doctor.Report) {
				expectIgnoreStepsCut(limit, report)
				Expect(report.Findings).To(BeEmpty(), "limit %d", limit)
				if report.Facts.FileCount == 3 {
					walked++
					Expect(report.Notices[0].Path).To(Equal("."), "limit %d: the walk was over", limit)
				}
			})
			Expect(walked).To(BeNumerically(">", 1), "limits that a check used up")
		}
	})
})

var _ = Describe("A missing file below a .gitignore that the run cannot use (review of PR 1514, M2)", func() {
	tree := func(files fstest.MapFS) fs.FS {
		files["docs/.gitignore"], files["docs/a.md"] = gitignore("one\n"), file("")
		return failingPathsFS{files, map[string]error{"open:docs/.gitignore": fs.ErrPermission}}
	}

	DescribeTable("gets a finding that says so, and does not block", func(files fstest.MapFS, want string) {
		report := runOnce(doctor.Input{FS: tree(files)})

		Expect(report.Complete).To(BeFalse())
		Expect(report.Findings).To(ConsistOf(And(HaveField("Blocking", BeFalse()), HaveField("Problem", ContainSubstring(want)))))
	},
		Entry("for an import", fstest.MapFS{"CLAUDE.md": file("@docs/gone.md\n")}, undecidedImport),
		Entry("for an import with a mark after it", fstest.MapFS{"CLAUDE.md": file("@docs/gone.md。\n")}, undecidedImport),
		Entry("for an import of a file in a folder that is not there either", fstest.MapFS{"CLAUDE.md": file("@docs/deep/gone.md\n")}, undecidedImport),
		Entry("for a link to nothing", fstest.MapFS{"CLAUDE.md": link("docs/gone.md")}, undecidedLink),
		Entry("for a link that lies there and leads elsewhere", fstest.MapFS{"docs/CLAUDE.md": link("../gone.md")}, undecidedLink),
		Entry("for a link to a missing folder", fstest.MapFS{"CLAUDE.md": file("text\n"), ".claude/rules": link("../docs/gone")}, undecidedLink),
	)

	DescribeTable("gets none for a broken link or a command's mention, which may name a file that git ignores", func(name, text string) {
		files := fstest.MapFS{"CLAUDE.md": file("text\n")}
		files[name] = file(text + "\n")

		Expect(runOnce(doctor.Input{FS: tree(files)}).Findings).To(BeEmpty())
	},
		Entry("a link", "CLAUDE.md", "[a](docs/gone.md)"),
		Entry("a link to a heading", "CLAUDE.md", "[a](docs/gone.md#setup)"),
		Entry("a mention", ".claude/commands/a.md", "@docs/gone.md"),
	)

	It("gets the advice for a submodule that is not checked out, when it lies in one", func() {
		files := fstest.MapFS{".gitmodules": file("[submodule \"lib\"]\n\tpath = docs/lib\n\turl = x\n"), "CLAUDE.md": file("@docs/lib/gone.md\n")}

		Expect(runOnce(doctor.Input{FS: tree(files)}).Findings).To(ConsistOf(HaveField("Remediation", ContainSubstring("git submodule update"))))
	})
})

var _ = Describe("Links that lead in a circle, one of which git ignores (review of PR 1514, round 2, M3)", func() {
	DescribeTable("warn and do not block, since the ignored one may lead elsewhere in another clone", func(tree fstest.MapFS, rule string) {
		tree[".gitignore"] = gitignore("b.md\n")

		Expect(findingsOf(runOnce(doctor.Input{FS: tree}), rule)).To(ConsistOf(And(HaveField("Blocking", BeFalse()), HaveField("Problem", MatchRegexp(saysGitIgnores.String())))))
	},
		Entry("where an import names one", fstest.MapFS{"CLAUDE.md": file("@a.md\n"), "a.md": link("b.md"), "b.md": link("a.md")}, "doctor/malformed-claude-import"),
		Entry("where one is a file that Claude Code loads by itself", fstest.MapFS{"CLAUDE.md": link("b.md"), "b.md": link("CLAUDE.md")}, "doctor/dangling-agent-link"),
	)
})

var _ = Describe("A file or folder that the run could not read, which may hold a shorter way to an import (review of PR 1514, round 2, M1)", func() {
	chain := func(more fstest.MapFS) fstest.MapFS {
		tree := fstest.MapFS{
			"CLAUDE.md": file("@1.md\n"), "1.md": file("@2.md\n"), "2.md": file("@3.md\n"), "3.md": file("@4.md\n"), "4.md": file("@5.md\n"), "5.md": file("text\n"),
		}
		maps.Copy(tree, more)
		return tree
	}
	shadowed := fstest.MapFS{
		"pkg/CLAUDE.md": file("text\n"), "pkg/AGENTS.md": file("@../5.md\n"), "pkg/api/AGENTS.md": file("@../../5.md\n"), "5.md": file("text\n"), "zz/CLAUDE.md": file("@../5.md\n"),
	}
	large := file("@../4.md\n" + strings.Repeat("x\n", 100))

	DescribeTable("makes an import that Claude Code may not load a warning", func(tree fstest.MapFS, failing, rule string, limits doctor.Limits) {
		in := doctor.Input{FS: tree}
		Expect(runOnce(in).Findings).To(BeEmpty())
		in.Limits = limits
		if failing != "" {
			in.FS = failingPathsFS{tree, map[string]error{failing: fs.ErrPermission}}
		}

		report := runOnce(in)

		Expect(report.Complete).To(BeFalse())
		Expect(findingsOf(report, rule)).To(ConsistOf(And(
			HaveField("Blocking", BeFalse()), HaveField("Severity", doctor.SeverityMedium), HaveField("Confidence", doctor.ConfidenceMedium), HaveField("Problem", ContainSubstring("Doctor did not see everything that Claude Code loads")),
		)))
	},
		Entry("past the last hop, for a folder", chain(fstest.MapFS{"zz/CLAUDE.md": file("@../4.md\n")}), "readdir:zz", "doctor/too-deep-claude-import", doctor.Limits{}),
		Entry("past the last hop, for a memory file", chain(fstest.MapFS{"zz/CLAUDE.md": file("@../4.md\n")}), "open:zz/CLAUDE.md", "doctor/too-deep-claude-import", doctor.Limits{}),
		Entry("past the last hop, for an imported file", chain(fstest.MapFS{"zz/CLAUDE.md": file("@a.md\n"), "zz/a.md": file("@../4.md\n")}), "open:zz/a.md", "doctor/too-deep-claude-import", doctor.Limits{}),
		Entry("past the last hop, for a memory file over max_file_bytes", chain(fstest.MapFS{"zz/CLAUDE.md": large}), "", "doctor/too-deep-claude-import", doctor.Limits{MaxFileBytes: 150}),
		Entry("past the last hop, for an import that max_edges left out, in an AGENTS.md that turned out to load", fstest.MapFS{
			"AGENTS.md": file("text\n"), "pkg/CLAUDE.md": file("@api/CLAUDE.md\n@../1.md\n"), "pkg/api/CLAUDE.md": file("text\n"), "pkg/api/AGENTS.md": file("@../../4.md\n"),
			"1.md": file("@2.md\n"), "2.md": file("@3.md\n"), "3.md": file("@4.md\n"), "4.md": file("@5.md\n"), "5.md": file("text\n"),
		}, "", "doctor/too-deep-claude-import", doctor.Limits{MaxEdges: 6}),
		Entry("taken for read already, for a folder", shadowed, "readdir:zz", "doctor/shadowed-claude-import", doctor.Limits{}),
		Entry("taken for read already, for a memory file", shadowed, "open:zz/CLAUDE.md", "doctor/shadowed-claude-import", doctor.Limits{}),
	)

	DescribeTable("makes it a warning too where the file that Claude Code would load is one that nothing reads, such as a pipe", func(name string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			"pkg/CLAUDE.md": file("@1.md\n"), "pkg/1.md": file("@2.md\n"), "pkg/2.md": file("@3.md\n"), "pkg/3.md": file("@4.md\n"), "pkg/4.md": file("@5.md\n"),
			"pkg/5.md": file("text\n"), name: {Mode: fs.ModeNamedPipe},
		}})

		Expect(report.Complete).To(BeFalse())
		Expect(findingsOf(report, "doctor/too-deep-claude-import")).To(ConsistOf(HaveField("Blocking", BeFalse())))
	},
		Entry("a CLAUDE.md", "zz/CLAUDE.md"),
		Entry("an AGENTS.md", "zz/AGENTS.md"),
	)

	It("leaves the finding as it is for a file that only an AGENTS.md imports which Claude Code leaves out", func() {
		tree := chain(fstest.MapFS{
			"AGENTS.md": file("@1.md\n"), "pkg/CLAUDE.md": file("text\n"), "pkg/AGENTS.md": file("@x.md\n"), "pkg/x.md": {}, "pkg/api/AGENTS.md": file("text\n"),
		})
		delete(tree, "CLAUDE.md")

		report := runOnce(doctor.Input{FS: failingPathsFS{tree, map[string]error{"open:pkg/x.md": fs.ErrPermission}}})

		Expect(report.Notices).To(ContainElement(And(HaveField("Code", doctor.NoticeUnreadableFile), HaveField("Path", "pkg/x.md"))))
		Expect(findingsOf(report, "doctor/too-deep-claude-import")).To(ConsistOf(HaveField("Blocking", BeTrue())))
	})

	It("says of an import that leads outside, past the last hop, what it says of any other", func() {
		said := func(tree fstest.MapFS, failing map[string]error) string {
			GinkgoHelper()
			found := findingsOf(runOnce(doctor.Input{FS: failingPathsFS{tree, failing}}), "doctor/external-claude-import")
			Expect(found).To(HaveLen(1))
			return found[0].Problem
		}
		late := chain(fstest.MapFS{"4.md": file("@~/notes.md\n"), "zz/CLAUDE.md": file("text\n")})

		Expect(said(late, map[string]error{"readdir:zz": fs.ErrPermission})).To(Equal(said(fstest.MapFS{"CLAUDE.md": file("@~/notes.md\n")}, nil)))
		Expect(said(late, nil)).To(ContainSubstring("four hops"))
	})

	DescribeTable("leaves the finding as it is where no way can lead through it", func(more fstest.MapFS, failing string, limits doctor.Limits) {
		in := doctor.Input{FS: failingPathsFS{chain(more), map[string]error{failing: fs.ErrPermission}}, Limits: limits}

		report := runOnce(in)

		Expect(report.Complete).To(BeFalse())
		Expect(findingsOf(report, "doctor/too-deep-claude-import")).To(ConsistOf(HaveField("Blocking", BeTrue())))
	},
		Entry("a file at the last hop", fstest.MapFS{"3.md": file("@4.md\n@b.md\n"), "b.md": {}}, "open:b.md", doctor.Limits{}),
		Entry("a .gitignore", fstest.MapFS{".gitignore": gitignore("one\n")}, "open:.gitignore", doctor.Limits{}),
		Entry("a .gitignore over max_file_bytes", fstest.MapFS{".gitignore": gitignore(strings.Repeat("one\n", 100))}, "", doctor.Limits{MaxFileBytes: 150}),
		Entry("a command", fstest.MapFS{".claude/commands/a.md": file("text\n")}, "open:.claude/commands/a.md", doctor.Limits{}),
	)
})

var _ = Describe("What a run that a limit cut short finds, over random repositories", func() {
	// claims are what a report says for certain: what blocks, and what git ignores. The path is the real file's, since a cut
	// run may meet the file at another of its paths.
	claims := func(tree fstest.MapFS, report doctor.Report) []string {
		said := []string{}
		for _, f := range report.Findings {
			subject := f.Subject.Text
			if f.RuleID == "doctor/dangling-agent-link" {
				subject = ""
			}
			about := f.RuleID + " " + realPathIn(tree, f.Path) + " " + subject
			if f.Blocking {
				said = append(said, "blocks: "+about)
			}
			if saysGitIgnores.MatchString(f.Problem) {
				said = append(said, "git ignores: "+about)
			}
		}
		return said
	}

	It("blocks for nothing, and says of nothing that git ignores it, that the whole run does not", func() {
		cut, blocked, ignored := 0, 0, 0
		for seed := range uint64(60) {
			tree := randomLoadedRepo(seed)
			scopes := [][]string{nil}
			for _, path := range sortedPaths(tree) {
				scopes = append(scopes, []string{path})
			}
			for _, paths := range scopes {
				in := doctor.Input{FS: tree, Paths: paths}
				whole := runOnce(in)
				want := claims(tree, whole)
				blocked += len(slices.DeleteFunc(slices.Clone(want), func(said string) bool { return !strings.HasPrefix(said, "blocks") }))
				ignored += len(slices.DeleteFunc(slices.Clone(want), func(said string) bool { return !strings.HasPrefix(said, "git") }))
				if !whole.Complete {
					continue
				}
				limits := []doctor.Limits{{MaxIgnoreBytes: 1}, {MaxIgnoreBytes: 20}}
				for n := 1; n < 30; n += 2 {
					limits = append(limits, doctor.Limits{MaxEntries: n})
				}
				for n, steps := 1, ignoreStepsOf(in); n < steps; n += max(1, steps/12) {
					limits = append(limits, doctor.Limits{MaxIgnoreSteps: n})
				}
				for _, in.Limits = range limits {
					report := runOnce(in)
					for _, said := range claims(tree, report) {
						Expect(want).To(ContainElement(said), "seed %d, paths %q, limits %+v", seed, paths, in.Limits)
					}
					if in.Limits.MaxIgnoreSteps > 0 {
						expectIgnoreStepsCut(in.Limits.MaxIgnoreSteps, report)
						cut++
					}
				}
			}
		}
		Expect([]int{cut, blocked, ignored}).To(HaveEach(BeNumerically(">", 50)), "runs cut, and claims to compare with")
	})
})
