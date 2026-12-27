package doctor_test

import (
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	readsAgentsFolder = "a coding agent that reads .agents, such as OpenAI Codex or GitHub Copilot,"
	readsClaudeSkills = "a coding agent that looks anywhere in .claude/skills, such as GitHub Copilot CLI,"
	readsLinkedSkills = "a coding agent that reads .agents, such as GitHub Copilot or Pi,"

	mayBeSkill       = "That is so only if the link was to lead to the folder of a skill, since its name looks like that of a file."
	mayHoldCommand   = "That is so only if the link was to lead to a folder of commands, since its name is not one that a command has."
	copilotHooksLost = "This is a symbolic link that leads to nothing, so GitHub Copilot loads no hooks from it."
	onlyForPlugin    = "That matters only to someone who installs this repository as a plugin."
	onlyHermesDocs   = "That is what its documentation says. Hermes may read an AGENTS.md or a CLAUDE.md in its place."
	onlyCrushDocs    = "That is what its documentation says. Crush also runs with no settings from the repository."
)

// warnsNeeded is the verdict on a link to nothing at a path that no agent loads by its name.
var warnsNeeded = verdict{danglingAgentLink, doctor.SeverityMedium, false, doctor.ConfidenceMedium, doctor.BasisHeuristic}

// neededBy is the problem of such a link, which who may need.
func neededBy(agent, who string) string {
	return "This is a symbolic link that leads to nothing, so " + agent + " finds nothing here when " + who + " needs it."
}

// linkFindings returns what the rule about links to nothing found.
func linkFindings(report doctor.Report) []doctor.Finding {
	return slices.DeleteFunc(slices.Clone(report.Findings), func(found doctor.Finding) bool { return found.RuleID != danglingAgentLink })
}

var _ = Describe("A link to nothing at an agent path that no agent loads a file from by its name, or whose place says less (consensus panel round 31, Q1; #1496)", func() {
	DescribeTable("blocks where an agent loses something it looks for by name", func(at, agent, what string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone"), "README.md": file("")}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(at))
		Expect(verdictOf(found[0])).To(Equal(blocksLink))
		Expect(found[0].Problem).To(HavePrefix(linkLoses(agent, what)))
		Expect(report.Notices).To(Equal([]doctor.Notice{dangling(at, doctor.ReasonNotExist)}))
		Expect(report.Complete).To(BeTrue())
	},
		Entry(nil, ".claude/skills/pdf", "Claude Code", "skill"),
		Entry(nil, "pkg/.claude/skills/pdf", "Claude Code", "skill"),
		Entry(nil, ".github/skills/pdf", "GitHub Copilot", "skill"),
		Entry(nil, ".agents/skills/pdf", readsAgentsFolder, "skill"),
		Entry(nil, ".pi/skills/pdf", "Pi", "skill"),
		Entry(nil, ".github/skills/office/tools/pdf/SKILL.md", "GitHub Copilot", "skill"),
		Entry(nil, ".agents/skills/office/pdf/SKILL.md", readsLinkedSkills, "skill"),
		Entry(nil, ".pi/skills/office/pdf/SKILL.md", "Pi", "skill"),
		Entry(nil, ".claude/skills/office/pdf/SKILL.md", readsClaudeSkills, "skill"),
		Entry(nil, ".claude/skills/SKILL.md", readsClaudeSkills, "skill"),
		Entry(nil, ".claude/skills/office/pdf", readsClaudeSkills, "skill"),
		Entry(nil, ".claude/skills/a/b/c/d/e/f/g/pdf", readsClaudeSkills, "skill"),
		Entry(nil, ".claude/skills/a/b/c/d/e/f/pdf/SKILL.md", readsClaudeSkills, "skill"),
		Entry(nil, ".github/skills/office/pdf", "GitHub Copilot", "skill"),
		Entry(nil, ".agents/skills/office/pdf", readsLinkedSkills, "skill"),
		Entry(nil, ".agents/skills/a/b/c/d/e/f/g/pdf", readsLinkedSkills, "skill"),
		Entry(nil, ".pi/skills/office/pdf", "Pi", "skill"),
		Entry(nil, ".agents/skills/SKILL.md", readsLinkedSkills, "skill"),
		Entry(nil, ".claude/settings.local.json", "Claude Code", "permissions, hooks or other settings"),
		Entry(nil, ".codex", "OpenAI Codex", "settings"),
		Entry(nil, ".codex/config.toml", "OpenAI Codex", "settings"),
		Entry(nil, ".gemini", "Gemini CLI", "settings, commands, skills or agents"),
		Entry(nil, ".gemini/settings.json", "Gemini CLI", "settings"),
		Entry(nil, ".pi/settings.json", "Pi", "settings"),
		Entry(nil, ".pi/skills/notes.md", "Pi", "skill"),
		Entry(nil, ".github/agents/team/x.agent.md", "GitHub Copilot", "agent"),
		Entry(nil, ".github/agents/team/go/y.md", "GitHub Copilot", "agent"),
		Entry(nil, ".claude/rules/agents.md", "Claude Code", "instructions"),
		Entry(nil, "pkg/.claude/rules/AGENTS.MD.md", "Claude Code", "instructions"),
		Entry(nil, ".claude/commands/agents.md", "Claude Code", "command"),
		Entry(nil, ".claude/agents/agents.md", "Claude Code", "subagent"),
		Entry(nil, ".github/agents/agents.md", "GitHub Copilot", "agent"),
		Entry(nil, ".claude/commands/team/.claude/skills/pdf/x.md", "Claude Code", "command"),
	)

	DescribeTable("does not say that Copilot says nothing of its hooks, since it reports a file that is not there (Copilot CLI 1.0.129)", func(at string) {
		found := linkFindings(runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone")}}))

		Expect(found).To(HaveLen(1))
		Expect(verdictOf(found[0])).To(Equal(blocksLink))
		Expect(found[0].Problem).To(Equal(copilotHooksLost))
	},
		Entry(nil, ".github/hooks/guard.json"),
		Entry(nil, ".github/hooks/team/go/guard.json"),
		Entry(nil, ".github/hooks/agent-shell/hooks.json"),
	)

	DescribeTable("warns where the loss depends on what the link was to lead to", func(at, agent, what, more string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone"), "README.md": file("")}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(verdictOf(found[0])).To(Equal(warnsNeeded))
		Expect(found[0].Problem).To(Equal(linkLoses(agent, what) + " " + more))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a name like a file's among Claude Code's skills", ".claude/skills/notes.md", "Claude Code", "skill", mayBeSkill),
		Entry("a hidden name there, such as .gitignore", ".claude/skills/.gitignore", "Claude Code", "skill", mayBeSkill),
		Entry("a name like a file's among Copilot's skills", ".github/skills/v1.2", "GitHub Copilot", "skill", mayBeSkill),
		Entry("a name like a file's among Pi's skills", ".pi/skills/v1.2", "Pi", "skill", mayBeSkill),
		Entry("a name like a file's among other skills", ".agents/skills/notes.md", readsAgentsFolder, "skill", mayBeSkill),
		Entry("the manifest of Codex's plugin", ".codex-plugin/plugin.json", "OpenAI Codex", "plugin", onlyForPlugin),
		Entry("the folder of Codex's plugin", ".codex-plugin", "OpenAI Codex", "plugin", onlyForPlugin),
		Entry("a file of Hermes", ".hermes.md", "Hermes Agent", "instructions", onlyHermesDocs),
		Entry("its other file", "HERMES.md", "Hermes Agent", "instructions", onlyHermesDocs),
		Entry("the settings of Crush", "crushrc", "Crush", "settings", onlyCrushDocs),
		Entry("the same, hidden", ".crushrc", "Crush", "settings", onlyCrushDocs),
		Entry("the same as JSON", "crush.json", "Crush", "settings", onlyCrushDocs),
		Entry("the same as JSON, hidden", ".crush.json", "Crush", "settings", onlyCrushDocs),
		Entry("a folder among the commands", ".claude/commands/team", "Claude Code", "command", mayHoldCommand),
		Entry("a folder among the subagents", ".claude/agents/team", "Claude Code", "subagent", "That is so only if the link was to lead to a folder of subagents, since its name is not one that a subagent has."),
		Entry("a folder among Copilot's instructions", ".github/instructions/go", "GitHub Copilot", "instructions", "That is so only if the link was to lead to a folder of instructions, since its name is not one that Copilot loads."),
	)

	DescribeTable("warns where a file is found only by what needs it", func(at, agent, who string, more fstest.MapFS) {
		tree := fstest.MapFS{at: link("gone"), "README.md": file("")}
		for name, content := range more {
			tree[name] = content
		}

		report := runOnce(doctor.Input{FS: tree})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(at))
		Expect(verdictOf(found[0])).To(Equal(warnsNeeded))
		Expect(found[0].Problem).To(Equal(neededBy(agent, who)))
		Expect(found[0].Remediation).To(Equal(danglingAdvice))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a skill's file", ".claude/skills/pdf/forms.md", "Claude Code", "a skill", nil),
		Entry("a skill's folder", ".claude/skills/pdf/templates", "Claude Code", "a skill", fstest.MapFS{".claude/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a folder two down from a skill of Claude Code", ".claude/skills/pdf/a/b", "Claude Code", "a skill", fstest.MapFS{".claude/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a folder where Claude Code's folder of skills is one skill", ".claude/skills/office/pdf", "Claude Code", "a skill", fstest.MapFS{".claude/skills/SKILL.md": file("Text.\n")}),
		Entry("a folder in a hidden one of Claude Code's", ".claude/skills/.old/pdf", "Claude Code", "a skill", nil),
		Entry("a hidden folder deeper down", ".claude/skills/office/.old", "Claude Code", "a skill", nil),
		Entry("a name like a file's deeper down among Claude Code's skills", ".claude/skills/office/pdf.md", "Claude Code", "a skill", nil),
		Entry("a SKILL.md below a skill, where Copilot looks no further", ".claude/skills/pdf/templates/SKILL.md", "Claude Code", "a skill", fstest.MapFS{".claude/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("the same two folders down", ".claude/skills/pdf/a/b/SKILL.md", "Claude Code", "a skill", fstest.MapFS{".claude/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a SKILL.md where the folder of skills is one skill", ".claude/skills/office/pdf/SKILL.md", "Claude Code", "a skill", fstest.MapFS{".claude/skills/SKILL.md": file("Text.\n")}),
		Entry("a SKILL.md deeper in a hidden folder", ".claude/skills/.old/pdf/SKILL.md", "Claude Code", "a skill", nil),
		Entry("a SKILL.md in a hidden folder deeper down", ".claude/skills/office/.old/SKILL.md", "Claude Code", "a skill", nil),
		Entry("a folder two down from a skill", ".github/skills/pdf/a/b", "GitHub Copilot", "a skill", fstest.MapFS{".github/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a folder in a hidden one", ".agents/skills/.old/pdf", readsAgentsFolder, "a skill", nil),
		Entry("a name like a file's deeper down", ".pi/skills/office/pdf.md", "Pi", "a skill", nil),
		Entry("a file of a skill of Copilot", ".github/skills/pdf/forms.md", "GitHub Copilot", "a skill", nil),
		Entry("a SKILL.md below another, where Copilot and Pi look no further", ".github/skills/pdf/templates/SKILL.md", "GitHub Copilot", "a skill", fstest.MapFS{".github/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("the same two folders down", ".agents/skills/pdf/a/b/SKILL.md", readsAgentsFolder, "a skill", fstest.MapFS{".agents/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a folder of a skill", ".agents/skills/pdf/templates", readsAgentsFolder, "a skill", fstest.MapFS{".agents/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a folder where the folder of skills is one skill", ".agents/skills/templates", readsAgentsFolder, "a skill", fstest.MapFS{".agents/skills/SKILL.md": file("Text.\n")}),
		Entry("a SKILL.md in a hidden folder, where no agent looks", ".github/skills/.old/pdf/SKILL.md", "GitHub Copilot", "a skill", nil),
		Entry("a hidden folder of skills", ".pi/skills/.old", "Pi", "a skill", nil),
		Entry("the same of Copilot", ".github/skills/.old", "GitHub Copilot", "a skill", nil),
		Entry("the same of the agents that read .agents", ".agents/skills/.old", readsAgentsFolder, "a skill", nil),
		Entry("a folder in a hidden one of Pi's", ".pi/skills/.old/pdf", "Pi", "a skill", nil),
		Entry("a folder of a skill of Pi", ".pi/skills/pdf/templates", "Pi", "a skill", fstest.MapFS{".pi/skills/pdf/SKILL.md": file("Text.\n")}),
		Entry("a SKILL.md right in a package's folder of skills", "pkg/.claude/skills/SKILL.md", "Claude Code", "a skill", nil),
		Entry("a script of Copilot's hooks", ".github/hooks/guard.sh", "GitHub Copilot", "a hook", nil),
		Entry("a hidden file of them, which Copilot does not load", ".github/hooks/.guard.json", "GitHub Copilot", "a hook", nil),
		Entry("one in a hidden folder", ".github/hooks/.old/guard.json", "GitHub Copilot", "a hook", nil),
		Entry("a hidden agent, which Copilot does not load", ".github/agents/.x.md", "GitHub Copilot", "an agent", nil),
		Entry("one in a hidden folder", ".github/agents/team/.old/x.md", "GitHub Copilot", "an agent", nil),
		Entry("a Markdown file deeper among Pi's skills", ".pi/skills/office/notes.md", "Pi", "a skill", nil),
		Entry("a Markdown file where Pi's folder of skills is one skill", ".pi/skills/notes.md", "Pi", "a skill", fstest.MapFS{".pi/skills/SKILL.md": file("Text.\n")}),
		Entry("a hidden Markdown file among Pi's skills", ".pi/skills/.notes.md", "Pi", "a skill", nil),
		Entry("a folder of them", ".github/hooks/agent-shell", "GitHub Copilot", "a hook", nil),
		Entry("a folder among Copilot's agents", ".github/agents/team", "GitHub Copilot", "an agent", nil),
		Entry("another file among Pi's prompts", ".pi/prompts/a.txt", "Pi", "a prompt", nil),
		Entry("another file in Codex's plugin", ".codex-plugin/icon.svg", "OpenAI Codex", "the plugin", nil),
		Entry("another file in .codex", ".codex/hooks/guard.sh", "OpenAI Codex", "a setting", nil),
		Entry("another file in .gemini", ".gemini/hooks/guard.sh", "Gemini CLI", "a setting", nil),
		Entry("another file in .pi", ".pi/themes/a.json", "Pi", "a setting", nil),
		Entry("another file in .claude", ".claude/statusline.sh", "Claude Code", "a setting, a hook or a command", nil),
	)

	It("blocks for a SKILL.md below a folder that is named like one", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".github/skills/pdf/SKILL.md/README.md": file(""), ".github/skills/pdf/a/SKILL.md": link("gone")}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Blocking).To(BeTrue())
	})

	DescribeTable("says nothing of one deeper in a package's .claude/skills, where neither Claude Code nor Copilot looks", func(at string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone")}})

		Expect(linkFindings(report)).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a SKILL.md", "pkg/.claude/skills/office/pdf/SKILL.md"),
		Entry("a folder", "pkg/.claude/skills/office/pdf"),
	)

	It("only warns where git ignores what a deeper skill of Copilot leads to", func() {
		for _, at := range []string{".claude/skills/SKILL.md", ".claude/skills/office/pdf"} {
			report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone"), ".gitignore": file("gone\n")}})

			Expect(linkFindings(report)).To(HaveLen(1))
			Expect(linkFindings(report)[0].Blocking).To(BeFalse(), at)
		}
	})

	It("knows a SKILL.md above that git ignores, since the agents do not ask git", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			".gitignore": file("/.github/skills/pdf/SKILL.md\n"), ".github/skills/pdf/SKILL.md": file("Text.\n"), ".github/skills/pdf/a/SKILL.md": link("gone"),
		}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Blocking).To(BeFalse())
	})
})
