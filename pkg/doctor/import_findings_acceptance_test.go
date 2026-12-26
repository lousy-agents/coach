package doctor_test

import (
	"context"
	"maps"
	"math"
	"regexp"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var fingerprintPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

var _ = Describe("Findings for Claude @imports (Task 7)", func() {
	Describe("the finding contract (AC-2.2, AC-2.3)", func() {
		It("carries every field of a finding, with the import's range in lines and byte columns", func() {
			report := runOnce(doctor.Input{FS: claudeTree("# Notes\n  @./missing.md\n", nil)})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect(finding.Fingerprint).To(MatchRegexp(fingerprintPattern.String()))
			finding.Fingerprint = ""
			Expect(finding).To(Equal(doctor.Finding{
				RuleID: malformedImport, RuleVersion: 3, ID: malformedImport + ":CLAUDE.md:2:3",
				Severity: doctor.SeverityHigh, Blocking: true, Confidence: doctor.ConfidenceHigh,
				Basis: doctor.BasisDeterministic, Path: "CLAUDE.md",
				Range:       &doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 3, EndColumn: 16},
				Subject:     doctor.RepositoryText{Text: "./missing.md"},
				Evidence:    doctor.RepositoryText{Text: "@./missing.md"},
				Problem:     "This @import names a file that does not exist in the repository, so Claude Code loads nothing for it.",
				Remediation: missingAdvice + notAnImport,
			}))
		})

		It("makes a run whose Claude files the checks read complete, with no check-failed notice for them", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@docs/a.md\n", fstest.MapFS{"docs/a.md": file("")})})

			expectNoFindings(report)
			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		})

		It("still gives an agent file no check reads a check-failed notice", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/commands/x.md": file("@x.md\n")}})

			Expect(report.Notices).To(Equal([]doctor.Notice{checkFailed(".claude/commands/x.md")}))
		})

		It("records each import as an edge in facts", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@docs/a.md\n@gone.md\n", fstest.MapFS{"docs/a.md": file("")})})

			Expect(report.Facts.Edges).To(Equal([]doctor.Edge{
				{From: "CLAUDE.md", Range: doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 1, EndColumn: 11}, Type: "hard-import",
					Target: doctor.RepositoryText{Text: "docs/a.md"}, To: "docs/a.md", Hop: 1, Status: doctor.EdgeOK},
				{From: "CLAUDE.md", Range: doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 9}, Type: "hard-import",
					Target: doctor.RepositoryText{Text: "gone.md"}, Hop: 1, Status: doctor.EdgeMissingTarget},
			}))
		})
	})

	DescribeTable("which rule finds an import, by where its target leads",
		func(content string, more fstest.MapFS, rule, status string) {
			report := runOnce(doctor.Input{FS: claudeTree(content, more), Limits: doctor.Limits{MaxFileBytes: 64}})

			Expect(findingsOf(report, rule)).To(HaveLen(1))
			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeStatus(status)))
		},
		Entry("a missing file", "@gone.md", nil, malformedImport, "missing-target"),
		Entry("a dangling link", "@gone.md", fstest.MapFS{"gone.md": link("nowhere.md")}, malformedImport, "missing-target"),
		Entry("a directory", "@./docs", fstest.MapFS{"docs/a.txt": file("")}, unreadImport, "not-regular"),
		Entry("a file that is not text", "@./logo.png", fstest.MapFS{"logo.png": file("")}, unreadImport, "not-text"),
		Entry("a file over max_file_bytes", "@big.md", fstest.MapFS{"big.md": file(strings.Repeat("x", 65))}, unreadImport, "too-large"),
		Entry("a home path (AC-5.3)", "@~/notes.md", nil, externalImport, "home"),
		Entry("an absolute path (AC-5.3)", "@/etc/notes.md", nil, externalImport, "absolute"),
		Entry("a path that rises above the root", "@../notes.md", nil, externalImport, "path-traversal"),
		Entry("a link that leads outside the root", "@shared.md", fstest.MapFS{"shared.md": link("../shared.md")}, externalImport, "symlink-outside"),
	)

	It("never reads an absolute or home import's target (AC-5.3)", func() {
		fsys := newImportRecordingFS(claudeTree("@/etc/notes.md\n@~/x.md\n", fstest.MapFS{"etc/notes.md": file(""), "~/x.md": file("")}))

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, externalImport)).To(ConsistOf("/etc/notes.md", "~/x.md"))
		Expect(fsys.calls("open:etc/notes.md") + fsys.calls("lstat:etc/notes.md") + fsys.calls("open:~/x.md")).To(BeZero())
	})

	It("reports an unread target over max_file_bytes with a limit-reached notice, since its own imports went unchecked", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@big.md\n", fstest.MapFS{"big.md": file(strings.Repeat("x", 65))}), Limits: doctor.Limits{MaxFileBytes: 64}})

		Expect(report.Notices).To(Equal([]doctor.Notice{limitReached("big.md", "max_file_bytes", 64)}))
		Expect(report.Complete).To(BeFalse())
	})

	It("reads each imported file once, however many imports name it", func() {
		fsys := newImportRecordingFS(fstest.MapFS{
			"CLAUDE.md": file("@shared.md\n"), ".claude/rules/a.md": file("@../../shared.md\n"), "shared.md": file("@gone.md\n"),
		})

		report := runOnce(doctor.Input{FS: fsys})

		Expect(fsys.calls("open:shared.md")).To(Equal(1))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
	})

	It("gives one finding for a file Claude loads at two paths, listing the other in related_locations (AC-2.1)", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": file("\n@gone.md\n"), ".claude/CLAUDE.md": link("../CLAUDE.md")}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Path).To(Equal(".claude/CLAUDE.md"))
		Expect(report.Findings[0].RelatedLocations).To(Equal([]doctor.Location{
			{Path: "CLAUDE.md", Range: &doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 1, EndColumn: 9}},
		}))
	})

	Describe("fingerprints (AC-2.4)", func() {
		It("stay the same when the import moves to another line", func() {
			before := runOnce(doctor.Input{FS: claudeTree("@gone.md\n", nil)})
			after := runOnce(doctor.Input{FS: claudeTree("# Added\n\nText @x and more\n@gone.md\n", nil)})

			Expect(after.Findings[0].Fingerprint).To(Equal(before.Findings[0].Fingerprint))
			Expect(after.Findings[0].ID).NotTo(Equal(before.Findings[0].ID))
		})

		It("differ for two imports of the same missing file", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@gone.md\n@gone.md\n", nil)})

			Expect(report.Findings).To(HaveLen(2))
			Expect(report.Findings[0].Fingerprint).NotTo(Equal(report.Findings[1].Fingerprint))
		})

		It("differ by rule, path and subject", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{
				"CLAUDE.md": file("@gone.md\n@other.md\n@~/gone.md\n"), ".claude/rules/a.md": file("@gone.md\n"),
			}})

			distinct := map[string]bool{}
			for _, finding := range report.Findings {
				distinct[finding.Fingerprint] = true
			}
			Expect(report.Findings).To(HaveLen(4))
			Expect(distinct).To(HaveLen(4))
		})
	})

	It("orders findings by blocking, severity and confidence, then path and range (AC-2.6, OQ-19)", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			"CLAUDE.md":          file("@~/x.md\n@./docs\n@gone.md\n"),
			".claude/rules/a.md": file("@gone.md\n"),
			"docs/a.txt":         file(""),
		}})

		ids := []string{}
		for _, finding := range report.Findings {
			ids = append(ids, finding.ID)
		}
		Expect(ids).To(Equal([]string{
			malformedImport + ":.claude/rules/a.md:1:1", malformedImport + ":CLAUDE.md:3:1",
			externalImport + ":CLAUDE.md:1:1", unreadImport + ":CLAUDE.md:2:1",
		}))
	})

	Describe("repository text in findings (AC-2.7, DR-15)", func() {
		It("cuts a long subject and evidence to 1,024 bytes and marks them truncated", func() {
			long := strings.Repeat("a", 2000) + ".md"
			report := runOnce(doctor.Input{FS: claudeTree("@"+long+"\n", nil)})

			finding := report.Findings[0]
			Expect(finding.Subject).To(Equal(doctor.RepositoryText{Text: long[:1024], Truncated: true}))
			Expect(finding.Evidence).To(Equal(doctor.RepositoryText{Text: "@" + long[:1023], Truncated: true}))
		})

		It("replaces each invalid UTF-8 byte with U+FFFD", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@g\xffone.md\n", nil)})

			Expect(report.Findings[0].Subject.Text).To(Equal("g\uFFFDone.md"))
		})

		It("finds a target name past PATH_MAX missing without asking the FS about it", func() {
			long := strings.Repeat("a", 5000) + ".md"
			fsys := newImportRecordingFS(claudeTree("@"+long+"\n", nil))

			report := runOnce(doctor.Input{FS: fsys})

			Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeMissingTarget))
			Expect(fsys.touched(long)).To(BeFalse())
		})
	})

	It("gives a token that may be prose, but names a file that is not text, a finding of lower confidence (AC-2.5)", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@logo.png\n", fstest.MapFS{"logo.png": file("")})})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Confidence).To(Equal(doctor.ConfidenceMedium))
		Expect(report.Findings[0].Basis).To(Equal(doctor.BasisHeuristic))
		Expect(report.Findings[0].Remediation).To(ContainSubstring("cannot tell"))
	})

	When("a run has more imports than max_edges", func() {
		It("records max_edges edges, then stops with a limit-reached notice at the importing file", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@a.md\n@b.md\n@c.md\n", nil), Limits: doctor.Limits{MaxEdges: 2}})

			Expect(edgeStatuses(report)).To(HaveLen(2))
			Expect(report.Notices).To(Equal([]doctor.Notice{limitReached("CLAUDE.md", "max_edges", 2)}))
			Expect(report.Complete).To(BeFalse())
		})

		It("is not complete when words that are no imports fill max_edges before one in the same paragraph", func() {
			report := runOnce(doctor.Input{FS: claudeTree(strings.Repeat("@name ", 3)+"@gone.md\n", nil), Limits: doctor.Limits{MaxEdges: 2}})

			Expect(report.Complete).To(BeFalse())
		})

		It("takes the largest limit there is", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@gone.md and @a.md\n", nil), Limits: doctor.Limits{MaxEdges: math.MaxInt}})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md", "a.md"}))
			Expect(report.Complete).To(BeTrue())
		})

		It("is complete with exactly max_edges imports", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@a.md\n@b.md\n", nil), Limits: doctor.Limits{MaxEdges: 2}})

			Expect(report.Complete).To(BeTrue())
		})
	})

	It("reports the spec_version with every finding's rule_version (AC-2.8)", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@gone.md\n", nil)})

		Expect(report.SpecVersion).To(MatchRegexp(`^\d+\.\d+\.\d+$`))
		Expect(report.Findings[0].RuleVersion).To(Equal(3))
	})
})

var _ = Describe("Presence rules (inventory.fileExists)", func() {
	DescribeTable("a harness in use with none of its instruction files",
		func(tree fstest.MapFS, rule, path string) {
			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect(finding.RuleID).To(Equal(rule))
			Expect(finding.Path).To(Equal(path))
			Expect(finding.Blocking).To(BeFalse())
			Expect(finding.Range).To(BeNil())
			Expect(finding.ID).To(Equal(rule + ":" + path + ":0:0"))
		},
		Entry("Claude, through its settings", treeOf(".claude/settings.json"), "doctor/missing-claude-md", "CLAUDE.md"),
		Entry("Copilot, through a skill", treeOf(".github/skills/x/SKILL.md"), "doctor/missing-copilot-instructions", ".github/copilot-instructions.md"),
		Entry("Codex, through its folder", treeOf(".codex/config.toml"), "doctor/missing-agents-md", "AGENTS.md"),
	)

	DescribeTable("says that a file that git ignores does not count, and not to overwrite one, since it is one person's own",
		func(name string, inUse fstest.MapFS) {
			tree := ignoring(name+"\n", fstest.MapFS{name: file("Text.\n")})
			maps.Copy(tree, inUse)

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].Problem).To(ContainSubstring("A file that git ignores does not count"))
			Expect(report.Findings[0].Remediation).To(ContainSubstring("do not overwrite it"))
		},
		Entry("AGENTS.md, for Codex", "AGENTS.md", treeOf(".codex/config.toml")),
		Entry("CLAUDE.md, for Claude Code", "CLAUDE.md", treeOf(".claude/settings.json")),
	)

	It("says nothing of an ignored file that the rule does not look for", func() {
		report := runOnce(doctor.Input{FS: ignoring("CLAUDE.local.md\n", fstest.MapFS{"CLAUDE.local.md": file("Text.\n"), ".codex/config.toml": file("")})})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Problem).NotTo(ContainSubstring("git ignores"))
	})

	DescribeTable("a harness with an instruction file, or no harness in use, has no presence finding",
		func(tree fstest.MapFS) {
			expectNoFindings(runOnce(doctor.Input{FS: tree}))
		},
		Entry("Claude with a nested CLAUDE.md", treeOf(".claude/settings.json", "packages/a/CLAUDE.md")),
		Entry("Claude with a rule", treeOf(".claude/rules/a.md")),
		Entry("Claude with AGENTS.md", treeOf(".claude/settings.json", "AGENTS.md")),
		Entry("only shared files", treeOf("AGENTS.md", ".agents/skills/x/SKILL.md")),
	)

	It("withholds presence findings when the walk ended early", func() {
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)
		tree := cancellingAtFS{MapFS: treeOf(".claude/settings.json", "b/CLAUDE.md"), at: "b", cancel: cancel}

		report, err := doctor.Run(ctx, doctor.Input{FS: tree})

		Expect(err).To(MatchError(context.Canceled))
		expectNoFindings(report)
	})

	It("keeps a presence finding's fingerprint when an unrelated file of the harness is added (review round 1, M7)", func() {
		before := runOnce(doctor.Input{FS: treeOf(".claude/settings.json")})
		after := runOnce(doctor.Input{FS: treeOf(".claude/settings.json", ".claude/agents/reviewer.md")})

		Expect(after.Findings[0].Fingerprint).To(Equal(before.Findings[0].Fingerprint))
	})

	It("withholds presence findings when the walk left part of the tree unread", func() {
		report := runOnce(doctor.Input{FS: treeOf(".claude/settings.json", "z/CLAUDE.md"), Limits: doctor.Limits{MaxEntries: 3}})

		Expect(report.Complete).To(BeFalse())
		expectNoFindings(report)
	})
})
