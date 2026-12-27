package doctor_test

import (
	"context"
	"io/fs"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What doctor could not look at silences only a presence rule whose file may be there (#1427; consensus panel round 25, Q1)", func() {
	const (
		missingClaude  = "doctor/missing-claude-md"
		missingAgents  = "doctor/missing-agents-md"
		missingCopilot = "doctor/missing-copilot-instructions"
	)
	// allInUse puts the three harnesses in use, with none of the files the presence rules look for.
	allInUse := func(more fstest.MapFS) fstest.MapFS {
		tree := fstest.MapFS{".claude/settings.json": file("{}"), ".codex/auth.json": file(""), ".github/agents/a.md": file("Text.\n")}
		for name, each := range more {
			tree[name] = each
		}
		return tree
	}
	denied := func(call string) map[string]error { return map[string]error{call: fs.ErrPermission} }
	given := func(report doctor.Report) []string {
		rules := []string{}
		for _, finding := range report.Findings {
			rules = append(rules, finding.RuleID)
		}
		return sorted(rules)
	}

	It("gives all three where nothing is hidden", func() {
		Expect(given(runOnce(doctor.Input{FS: allInUse(nil)}))).To(Equal([]string{missingAgents, missingClaude, missingCopilot}))
	})

	DescribeTable("a link out of the repository",
		func(path string, silenced ...string) {
			report := runOnce(doctor.Input{FS: allInUse(fstest.MapFS{path: link("../../../../outside")})})

			want := []string{}
			for _, rule := range []string{missingAgents, missingClaude, missingCopilot} {
				if !slices.Contains(silenced, rule) {
					want = append(want, rule)
				}
			}
			Expect(given(report)).To(Equal(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("at Codex's settings", ".codex/config.toml"),
		Entry("at AGENTS.md, which Claude Code reads too", "AGENTS.md", missingAgents, missingClaude),
		Entry("at AGENTS.override.md", "AGENTS.override.md", missingAgents),
		Entry("at CLAUDE.md", "CLAUDE.md", missingClaude),
		Entry("at CLAUDE.local.md", "CLAUDE.local.md", missingClaude),
		Entry("at a package's CLAUDE.md", "pkg/CLAUDE.md", missingClaude),
		Entry("at a package's AGENTS.md, which Codex does not read from the root", "pkg/AGENTS.md", missingClaude),
		Entry("at .claude/CLAUDE.md", ".claude/CLAUDE.md", missingClaude),
		Entry("at a rule", ".claude/rules/r.md", missingClaude),
		Entry("at the rules folder", ".claude/rules", missingClaude),
		Entry("at a folder of rules", ".claude/rules/team", missingClaude),
		Entry("at a package's .claude folder", "pkg/.claude", missingClaude),
		Entry("at a skill's folder, which may hold a CLAUDE.md", ".claude/skills/pdf", missingClaude),
		Entry("at Copilot's instructions", ".github/copilot-instructions.md", missingCopilot),
		Entry("at Claude Code's personal settings", ".claude/settings.local.json"),
		Entry("at a command, which is a file", ".claude/commands/x.md"),
	)

	It("silences the rule for a file in a folder that is a link itself", func() {
		tree := fstest.MapFS{".claude/settings.json": file("{}"), ".codex/auth.json": file(""), ".github": link("../../outside")}

		Expect(given(runOnce(doctor.Input{FS: tree}))).To(Equal([]string{missingAgents}), "a .github folder may hold a CLAUDE.md as well")
	})

	It("silences no rule for a link that leads nowhere at Codex's settings, which hides no file", func() {
		report := runOnce(doctor.Input{FS: allInUse(fstest.MapFS{".codex/config.toml": link("gone.toml")})})

		Expect(given(report)).To(Equal([]string{danglingAgentLink, missingAgents, missingClaude, missingCopilot}))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("anything else that hides a file",
		func(fsys fs.FS, limits doctor.Limits, want ...string) {
			report := runOnce(doctor.Input{FS: fsys, Limits: limits})

			Expect(given(report)).To(Equal(append([]string{}, want...)))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a limit silences every rule", allInUse(fstest.MapFS{"a/b/c/d.txt": file("")}), doctor.Limits{MaxDepth: 2}),
		Entry("a folder that cannot be listed", failingPathsFS{tree: allInUse(fstest.MapFS{"pkg/x.txt": file("")}), failing: denied("readdir:pkg")}, doctor.Limits{}, missingAgents, missingCopilot),
		Entry("Copilot's folder, which cannot be listed", failingPathsFS{tree: fstest.MapFS{".claude/settings.json": file("{}"), ".codex/auth.json": file(""), ".github/x.txt": file("")}, failing: denied("readdir:.github")}, doctor.Limits{}, missingAgents),
		Entry("Copilot's folder, whose listing holds a name twice", extraEntriesFS{MapFS: allInUse(nil), extra: []fs.DirEntry{namedEntry("agents")}, at: ".github"}, doctor.Limits{}, missingAgents),
		Entry("a folder that cannot be listed, whose name ends as a file's", failingPathsFS{tree: allInUse(fstest.MapFS{"app.js/x.txt": file("")}), failing: denied("readdir:app.js")}, doctor.Limits{}, missingAgents, missingCopilot),
		Entry("a named pipe among Claude Code's files, which holds none", allInUse(fstest.MapFS{".claude/skills/pdf/SKILL.md": {Mode: fs.ModeNamedPipe}, ".claude/hooks/check": {Mode: fs.ModeNamedPipe}}), doctor.Limits{}, missingAgents, missingClaude, missingCopilot),
		Entry("the root, whose listing holds a name that is no name", extraEntriesFS{MapFS: allInUse(nil), extra: []fs.DirEntry{namedEntry("a/b")}}, doctor.Limits{}),
		Entry("a .gitignore that cannot be read, which may bring back a file below it", failingPathsFS{tree: allInUse(fstest.MapFS{"pkg/.gitignore": file("")}), failing: denied("open:pkg/.gitignore")}, doctor.Limits{}, missingAgents, missingCopilot),
		Entry("a CLAUDE.md that is a named pipe", allInUse(fstest.MapFS{"CLAUDE.md": {Mode: fs.ModeNamedPipe}}), doctor.Limits{}, missingAgents, missingCopilot),
	)

	It("silences every rule once the run is cancelled during the walk, which may have come to the file next", func() {
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)
		tree := allInUse(fstest.MapFS{"zz/x.txt": file("")})

		report, err := doctor.Run(ctx, doctor.Input{FS: cancelAtFS{tree: tree, at: "zz", cancel: cancel}})

		Expect(err).To(MatchError(context.Canceled))
		Expect(given(report)).To(BeEmpty())
	})

	DescribeTable("the advice about a file that is there and that git ignores says whom to ask, so that no agent writes over it or adds it to git (#1427)",
		func(tree fstest.MapFS, ignored, rule string) {
			report := runOnce(doctor.Input{FS: ignoring(ignored+"\n", allInUse(tree))})

			found := findingsOf(report, rule)
			Expect(found).To(HaveLen(1))
			Expect(found[0].Problem).To(HaveSuffix(" A file that git ignores does not count, since no other clone has it."))
			Expect(found[0].Remediation).To(HaveSuffix(" Such a file is there already, and git ignores it: do not overwrite it, and ask the person whose file it is before you change it or add it to git."))
		},
		Entry("AGENTS.md", fstest.MapFS{"AGENTS.md": file("Mine.\n")}, "/AGENTS.md", missingAgents),
		Entry("CLAUDE.local.md", fstest.MapFS{"CLAUDE.local.md": file("Mine.\n")}, "CLAUDE.local.md", missingClaude),
		Entry("Copilot's instructions", fstest.MapFS{".github/copilot-instructions.md": file("Mine.\n")}, "copilot-instructions.md", missingCopilot),
	)

	It("says nothing of git where no such file is there", func() {
		report := runOnce(doctor.Input{FS: ignoring("copilot-instructions.md\nAGENTS.md\nCLAUDE.md\n", allInUse(nil))})

		for _, finding := range report.Findings {
			Expect(finding.Remediation).NotTo(ContainSubstring("git ignores"), finding.RuleID)
		}
		Expect(report.Findings).To(HaveLen(3))
	})
})

// cancelAtFS cancels the run's context when the run lists the folder at.
type cancelAtFS struct {
	tree   fstest.MapFS
	at     string
	cancel context.CancelFunc
}

func (c cancelAtFS) Open(name string) (fs.File, error) {
	if name == c.at {
		c.cancel()
	}
	return c.tree.Open(name)
}

func (c cancelAtFS) ReadLink(name string) (string, error)   { return c.tree.ReadLink(name) }
func (c cancelAtFS) Lstat(name string) (fs.FileInfo, error) { return c.tree.Lstat(name) }
