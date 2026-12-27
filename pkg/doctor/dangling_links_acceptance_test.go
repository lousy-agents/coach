package doctor_test

import (
	"path"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	danglingAgentLink = "doctor/dangling-agent-link"

	danglingAdvice = "Make the link lead to what it was meant for, or put that in the link's place. If it is gone for good, remove the link. Do not create an empty file only to clear this finding."

	ignoresCase = "That is so only where the file system ignores case, as on macOS and Windows, because the file's name there is AGENTS.md."

	noEmptyFile = " Do not create an empty file only to clear this finding."

	danglingInSubmodule       = " The link leads into a git submodule that is not checked out: its folder is empty or not there."
	danglingInSubmoduleAdvice = "Check out the submodule, with `git submodule update --init --recursive` or with `submodules: recursive` for actions/checkout, or make the link lead to a file outside it." + noEmptyFile
	danglingToIgnored         = " Git ignores what the link leads to, so a clone has it only where someone puts it there."
	danglingToIgnoredAdvice   = "Create the ignored file or folder, or point the link at one that git tracks." + noEmptyFile
	danglingIgnored           = " Git ignores the link itself, so other clones do not have it unless someone adds it there."
	danglingIgnoredAdvice     = "Point the link at a file or folder that exists, or remove it." + noEmptyFile
)

// blocksLink is the verdict on a link to nothing at an agent file's path.
var blocksLink = verdict{danglingAgentLink, doctor.SeverityHigh, true, doctor.ConfidenceHigh, doctor.BasisDeterministic}

// warnsLink is the verdict on one that may lead to nothing in this checkout alone.
var warnsLink = verdict{danglingAgentLink, doctor.SeverityMedium, false, doctor.ConfidenceHigh, doctor.BasisDeterministic}

// linkLoses is the problem of a link to nothing from which agent loads none of what.
func linkLoses(agent, what string) string {
	return "This is a symbolic link that leads to nothing, so " + agent + " loads no " + what + " from it and says nothing."
}

const readsAgentsMD = "a coding agent that reads AGENTS.md, such as OpenAI Codex or GitHub Copilot,"

// rootShared is a .gitmodules that names one submodule, at shared.
var rootShared = file("[submodule \"shared\"]\n\tpath = shared\n")

var danglingMemoryProblem = linkLoses("Claude Code", "instructions")

var _ = Describe("A link to nothing where an agent would load instructions (the maintainer, 2026-12-27, and consensus panel rounds 29, Q3, and 31, Q1; #1392)", func() {
	DescribeTable("blocks, names who loses what, and leaves the run complete", func(at, agent, what string) {
		for why, target := range map[doctor.NoticeReason]string{doctor.ReasonNotExist: "gone", doctor.ReasonLoop: path.Base(at)} {
			report := runOnce(doctor.Input{FS: fstest.MapFS{at: link(target), "README.md": file("")}})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect(verdictOf(finding)).To(Equal(blocksLink))
			Expect([]string{finding.Path, finding.Subject.Text, finding.Evidence.Text}).To(Equal([]string{at, at, ""}))
			Expect(finding.Range).To(BeNil())
			Expect(finding.Problem).To(HavePrefix(linkLoses(agent, what)))
			Expect(finding.Remediation).To(Equal(danglingAdvice))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Notices).To(Equal([]doctor.Notice{dangling(at, why)}))
		}
	},
		Entry(nil, "CLAUDE.md", "Claude Code", "instructions"),
		Entry(nil, ".claude/CLAUDE.md", "Claude Code", "instructions"),
		Entry(nil, "pkg/api/CLAUDE.md", "Claude Code", "instructions"),
		Entry(nil, "CLAUDE.local.md", "Claude Code", "instructions"),
		Entry(nil, "pkg/CLAUDE.local.md", "Claude Code", "instructions"),
		Entry(nil, ".claude/rules/a.md", "Claude Code", "instructions"),
		Entry(nil, "pkg/.claude/rules/team/a.md", "Claude Code", "instructions"),
		Entry(nil, "AGENTS.md", readsAgentsMD, "instructions"),
		Entry(nil, "pkg/AGENTS.md", readsAgentsMD, "instructions"),
		Entry(nil, ".claude/AGENTS.md", readsAgentsMD, "instructions"),
		Entry(nil, "AGENTS.override.md", "OpenAI Codex", "instructions"),
		Entry(nil, "pkg/AGENTS.override.md", "OpenAI Codex", "instructions"),
		Entry(nil, "GEMINI.md", "a coding agent that reads GEMINI.md, such as Gemini CLI or GitHub Copilot,", "instructions"),
		Entry(nil, ".github/copilot-instructions.md", "GitHub Copilot", "instructions"),
		Entry(nil, ".github/instructions/go/a.instructions.md", "GitHub Copilot", "instructions"),
		Entry(nil, ".claude/settings.json", "Claude Code", "permissions, hooks or other settings"),
		Entry(nil, ".github/hooks/guard.json", "GitHub Copilot", "hooks"),
		Entry(nil, ".github/hooks/agent-shell/hooks.json", "GitHub Copilot", "hooks"),
		Entry(nil, ".claude/skills/a/SKILL.md", "Claude Code", "skill"),
		Entry(nil, "pkg/.claude/skills/a/SKILL.md", "Claude Code", "skill"),
		Entry(nil, ".github/skills/a/SKILL.md", "GitHub Copilot", "skill"),
		Entry(nil, ".agents/skills/a/SKILL.md", "a coding agent that reads .agents, such as OpenAI Codex or GitHub Copilot,", "skill"),
		Entry(nil, ".pi/skills/a/SKILL.md", "Pi", "skill"),
		Entry(nil, ".pi/prompts/a.md", "Pi", "prompt"),
		Entry(nil, ".claude/agents/team/a.md", "Claude Code", "subagent"),
		Entry(nil, ".claude/commands/team/a.md", "Claude Code", "command"),
		Entry(nil, ".github/agents/a.agent.md", "GitHub Copilot", "agent"),
		Entry(nil, ".claude", "Claude Code", "instructions, rules, settings, commands, skills or subagents"),
		Entry(nil, "pkg/.claude", "Claude Code", "instructions, rules, settings, commands, skills or subagents"),
		Entry(nil, ".claude/rules", "Claude Code", "rules"),
		Entry(nil, "pkg/.claude/rules", "Claude Code", "rules"),
		Entry(nil, ".claude/skills", "Claude Code", "skills"),
		Entry(nil, "pkg/.claude/skills", "Claude Code", "skills"),
		Entry(nil, ".claude/agents", "Claude Code", "subagents"),
		Entry(nil, ".claude/commands", "Claude Code", "commands"),
		Entry(nil, ".claude/hooks", "Claude Code", "hook scripts"),
		Entry(nil, ".github", "GitHub Copilot", "instructions, skills, agents or hooks"),
		Entry(nil, ".github/instructions", "GitHub Copilot", "instructions"),
		Entry(nil, ".github/skills", "GitHub Copilot", "skills"),
		Entry(nil, ".github/agents", "GitHub Copilot", "agents"),
		Entry(nil, ".github/hooks", "GitHub Copilot", "hooks"),
		Entry(nil, ".agents", "a coding agent that reads .agents, such as OpenAI Codex or GitHub Copilot,", "skills"),
		Entry(nil, ".agents/skills", "a coding agent that reads .agents, such as OpenAI Codex or GitHub Copilot,", "skills"),
		Entry(nil, ".pi", "Pi", "skills or prompts"),
		Entry(nil, ".pi/skills", "Pi", "skills"),
		Entry(nil, ".pi/prompts", "Pi", "prompts"),
		Entry(nil, ".codex-plugin", "OpenAI Codex", "plugin"),
	)

	DescribeTable("says what else the reader should know", func(at, more string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone")}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Problem).To(HaveSuffix(" says nothing. " + more))
	},
		Entry(nil, "AGENTS.override.md", "Codex may read an AGENTS.md in the same folder in its place."),
		Entry(nil, ".claude/settings.json", "What its deny rules and hooks were to stop is then not stopped."),
	)

	DescribeTable("warns where the loss depends on more than the commit", func(at, agent, what, more string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone")}})

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(verdictOf(finding)).To(Equal(verdict{danglingAgentLink, doctor.SeverityMedium, false, doctor.ConfidenceMedium, doctor.BasisHeuristic}))
		Expect(finding.Problem).To(Equal(linkLoses(agent, what) + " " + more))
		Expect(finding.Remediation).To(Equal(danglingAdvice))
		Expect(report.Complete).To(BeTrue())
	},
		Entry(nil, "AGENTS.MD", readsAgentsMD, "instructions", ignoresCase),
		Entry(nil, "pkg/agents.md", readsAgentsMD, "instructions", ignoresCase),
		Entry(nil, ".claude/rules/shared", "Claude Code", "rules", "That is so only if the link was to lead to a folder of rules, since its name is not one that a rule has."),
	)

	It("applies no claudeMdExcludes when the settings are a link to nothing, as Claude Code does", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/settings.json": link("gone"), "CLAUDE.md": file("@lost.md\n")}})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{".claude/settings.json"}))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"lost.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("stands in for the finding that the file is missing", func(tree fstest.MapFS) {
		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].RuleID).To(Equal(danglingAgentLink))
	},
		Entry("a CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("gone.md"), ".claude/settings.json": file("{}")}),
		Entry("the .claude folder", fstest.MapFS{".claude": link("gone"), "pkg/CLAUDE.md": file("x")}),
		Entry("a CLAUDE.md of a folder below, with none at the root", fstest.MapFS{"pkg/CLAUDE.md": link("gone.md"), ".claude/settings.json": file("{}")}),
		Entry("Copilot's instructions", fstest.MapFS{".github/copilot-instructions.md": link("gone.md"), ".github/agents/a.md": file("x")}),
		Entry("an AGENTS.override.md", fstest.MapFS{"AGENTS.override.md": link("gone.md"), ".codex/config.toml": file("")}),
	)

	It("blocks beside an AGENTS.md, which Claude Code then reads", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": link("gone.md"), "AGENTS.md": file("@lost.md\n")}})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{"CLAUDE.md"}))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"lost.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	It("reports one once, at the first path that links give it, with the others", func() {
		tree := fstest.MapFS{"base/pkg/CLAUDE.md": link("gone.md"), "app": link("base")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{"app/pkg/CLAUDE.md"}))
		Expect(report.Findings[0].RelatedLocations).To(Equal([]doctor.Location{{Path: "base/pkg/CLAUDE.md"}}))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("warns where the cause is this checkout, or a file kept out of git (consensus panel round 32, Q1)", func(at string, tree fstest.MapFS, cause, advice string) {
		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(verdictOf(finding)).To(Equal(warnsLink))
		Expect(finding.Path).To(Equal(at))
		Expect(finding.Problem).To(HaveSuffix("says nothing." + cause))
		Expect(finding.Remediation).To(Equal(advice))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a submodule whose folder is not there", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("shared/CLAUDE.md"), ".gitmodules": rootShared}, danglingInSubmodule, danglingInSubmoduleAdvice),
		Entry("a submodule whose folder is empty", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("shared/CLAUDE.md"), ".gitmodules": rootShared, "shared": emptyFolder}, danglingInSubmodule, danglingInSubmoduleAdvice),
		Entry("the submodule's own folder", ".claude", fstest.MapFS{".claude": link("shared"), ".gitmodules": rootShared}, danglingInSubmodule, danglingInSubmoduleAdvice),
		Entry("a file that git ignores", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("mine.md\n")}, danglingToIgnored, danglingToIgnoredAdvice),
		Entry("a folder that git ignores", ".claude/skills", fstest.MapFS{".claude/skills": link("../built/skills"), ".gitignore": file("built/\n")}, danglingToIgnored, danglingToIgnoredAdvice),
		Entry("a link right to a folder that git ignores", ".claude/skills", fstest.MapFS{".claude/skills": link("../built"), ".gitignore": file("built/\n")}, danglingToIgnored, danglingToIgnoredAdvice),
		Entry("another link, which git ignores", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("mine.md"), "mine.md": link("gone.md"), ".gitignore": file("mine.md\n")}, danglingToIgnored, danglingToIgnoredAdvice),
		Entry("a file in a submodule that git ignores", "AGENTS.md", fstest.MapFS{"AGENTS.md": link("shared/a.local.md"), ".gitmodules": rootShared, ".gitignore": file("*.local.md\n")}, danglingToIgnored, danglingToIgnoredAdvice),
		Entry("a personal file that git ignores itself", "CLAUDE.local.md", fstest.MapFS{"CLAUDE.local.md": link("gone"), ".gitignore": file("CLAUDE.local.md\n")}, danglingIgnored, danglingIgnoredAdvice),
		Entry("one that leads in a circle and git ignores", "CLAUDE.local.md", fstest.MapFS{"CLAUDE.local.md": link("CLAUDE.local.md"), ".gitignore": file("*.local.md\n")}, danglingIgnored, danglingIgnoredAdvice),
		Entry("one in a folder that git ignores", ".claude/rules", fstest.MapFS{".claude/rules": link("gone"), ".gitignore": file(".claude\n")}, danglingIgnored, danglingIgnoredAdvice),
		Entry("one that git ignores, to a file that it ignores", "CLAUDE.local.md", fstest.MapFS{"CLAUDE.local.md": link("mine.md"), ".gitignore": file("*.local.md\nmine.md\n")}, danglingIgnored, danglingIgnoredAdvice),
		Entry("a rule that the .gitignore of its folder names", ".claude/rules/mine.md", fstest.MapFS{".claude/rules/mine.md": link("gone"), ".claude/rules/.gitignore": file("mine.md\n")}, danglingIgnored, danglingIgnoredAdvice),
	)

	DescribeTable("blocks beside what only looks like one of those", func(at string, tree fstest.MapFS) {
		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
		Expect(report.Findings[0].Path).To(Equal(at))
		Expect(report.Findings[0].Problem).To(HaveSuffix("says nothing."))
		Expect(report.Findings[0].Remediation).To(Equal(danglingAdvice))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a submodule that is checked out", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("shared/CLAUDE.md"), ".gitmodules": rootShared, "shared/README.md": file("")}),
		Entry("a target that a ! pattern keeps", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("*.md\n!mine.md\n!CLAUDE.md\n")}),
		Entry("a target whose name a rule gives to folders alone", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("STYLE.md"), ".gitignore": file("*/\n")}),
		Entry("a target that no rule matches", "CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("other.md\n")}),
		Entry("a link whose name an ignore rule gives to folders alone", ".claude/rules", fstest.MapFS{".claude/rules": link("gone"), ".gitignore": file("rules/\n")}),
	)

	It("goes by where the link is read, not by a path that another link gives it", func() {
		tree := fstest.MapFS{"base/pkg/CLAUDE.md": link("gone.md"), "app": link("base"), ".gitignore": file("base/pkg/CLAUDE.md\n")}

		Expect(verdictOf(runOnce(doctor.Input{FS: tree}).Findings[0])).To(Equal(warnsLink))
	})

	It("stays unsure at a place where the loss depends on more, and says why the link leads to nothing", func() {
		tree := fstest.MapFS{"agents.md": link("mine.md"), ".gitignore": file("mine.md\n")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(verdictOf(report.Findings[0])).To(Equal(verdict{danglingAgentLink, doctor.SeverityMedium, false, doctor.ConfidenceMedium, doctor.BasisHeuristic}))
		Expect(report.Findings[0].Problem).To(HaveSuffix(danglingToIgnored))
	})

	It("ignores no link when the caller turns the ignore rules off", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("mine.md\nCLAUDE.md\n")}

		report := runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Disable: true}})

		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
	})

	It("does not speak of a submodule when .gitmodules cannot be read, and leaves the run incomplete", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("shared/CLAUDE.md"), ".gitmodules": file(strings.Repeat("#", 200))}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 100}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Problem).To(Equal(danglingMemoryProblem))
		Expect(report.Complete).To(BeFalse())
	})

	It("reports each link of a chain that leads to nothing", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": link("AGENTS.md"), "AGENTS.md": link("gone.md")}})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{"AGENTS.md", "CLAUDE.md"}))
		Expect(report.Findings).To(HaveLen(2))
	})

	It("reports a .claude that leads to nothing beside a CLAUDE.md, whose imports it still checks", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude": link("gone"), "CLAUDE.md": file("@lost.md\n")}})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{".claude"}))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"lost.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("gives none for one that claudeMdExcludes names", func(at string) {
		tree := fstest.MapFS{at: link("gone.md"), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/*.md"]}`)}

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, danglingAgentLink)).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	},
		Entry(nil, "CLAUDE.md"), Entry(nil, "CLAUDE.local.md"), Entry(nil, ".claude/rules/a.md"),
	)

	It("blocks for an AGENTS.md that claudeMdExcludes names, which other agents read all the same", func() {
		tree := fstest.MapFS{"AGENTS.md": link("gone.md"), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/AGENTS.md"]}`)}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), danglingAgentLink)).To(Equal([]string{"AGENTS.md"}))
	})

	It("leaves the run incomplete where Claude Code may drop the settings that exclude it, since it would block then", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("gone.md"), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/CLAUDE.md"], "env": {}}`)}

		report := runOnce(doctor.Input{FS: tree})

		expectNoFindings(report)
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeHarnessBehaviorUnverified, Count: 1}}))
	})

	It("leaves the run complete where the settings that exclude it may be dropped, since it would only warn then", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("mine.md\n"), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/CLAUDE.md"], "env": {}}`)}

		report := runOnce(doctor.Input{FS: tree})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("leaves the run incomplete at other agent paths, as before", func(at string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone"), "README.md": file("")}})

		expectNoFindings(report)
		Expect(report.Notices).To(Equal([]doctor.Notice{unresolved(at, doctor.ReasonNotExist)}))
	},
		Entry(nil, ".claude/settings.local.json"), Entry(nil, ".claude/hooks/guard.sh"), Entry(nil, ".claude/skills/a"),
		Entry(nil, ".claude/skills/a/forms.md"), Entry(nil, ".github/hooks/guard.sh"), Entry(nil, ".github/hooks/agent-shell"),
		Entry(nil, ".codex-plugin/plugin.json"), Entry(nil, ".codex"), Entry(nil, ".gemini"),
	)
})
