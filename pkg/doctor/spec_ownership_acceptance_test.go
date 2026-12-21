package doctor_test

import (
	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("which harness a file belongs to, as the spec documents it (AC-8.2)", func() {
	var spec doctor.SpecData

	BeforeEach(func() {
		builtin, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		spec = *builtin
	})

	DescribeTable("a file's harness",
		func(file, owner string) {
			Expect(specOwner(spec, file)).To(Equal(owner))
			Expect(doctor.HarnessOf(file)).To(Equal(owner), "the library decides as the spec documents")
		},
		Entry("a root CLAUDE.md belongs to claude", "CLAUDE.md", "claude"),
		Entry("a Claude memory file inside a Copilot skill belongs to claude",
			".github/skills/x/CLAUDE.md", "claude"),
		Entry("a Claude memory file inside a skill two harnesses share belongs to claude",
			".agents/skills/x/CLAUDE.local.md", "claude"),
		Entry("a Claude memory file in a suffix-restricted directory belongs to claude",
			".github/instructions/CLAUDE.md", "claude"),
		Entry("a subdirectory's own Claude rules file belongs to claude", "packages/a/.claude/rules/t.md", "claude"),
		Entry("a CLAUDE.md a Copilot agent location loads stays Copilot's", ".github/agents/CLAUDE.md", "copilot"),
		Entry("a file a suffix-restricted directory does not load belongs to no harness",
			".github/instructions/README.md", ""),
		Entry("a nested file a suffix-restricted directory does not load belongs to no harness",
			".github/instructions/team/README.md", ""),
		Entry("a file with the directory's suffix belongs to its harness",
			".github/instructions/a.instructions.md", "copilot"),
		Entry("an agents file in a suffix-restricted directory is still shared", ".github/instructions/AGENTS.md",
			sharedHarness),
		Entry("a skill two harnesses claim is shared", ".agents/skills/x/SKILL.md", sharedHarness),
		Entry("a nested AGENTS.md is shared", "packages/a/AGENTS.md", sharedHarness),
		Entry("a nested AGENTS.override.md belongs to codex", "packages/a/AGENTS.override.md", "codex"),
		Entry("a Claude settings file belongs to claude", ".claude/settings.json", "claude"),
		Entry("an ordinary file belongs to no harness", "docs/README.md", ""),
	)

	DescribeTable("the harnesses a tree puts in use",
		func(files, inUse []string) {
			Expect(harnessesInUse(spec, files)).To(Equal(inUse))
		},
		Entry("shared files alone put neither Copilot nor Codex in use",
			[]string{"AGENTS.md", ".agents/skills/x/SKILL.md", "packages/a/AGENTS.md"}, []string{}),
		Entry("a stray README under .github/instructions puts no harness in use",
			[]string{".github/instructions/README.md"}, []string{}),
		Entry("a Claude memory file inside a Copilot skill puts only Claude in use",
			[]string{".github/skills/x/CLAUDE.md"}, []string{"claude"}),
		Entry("a Copilot skill puts Copilot in use", []string{".github/skills/x/SKILL.md", "AGENTS.md"},
			[]string{"copilot"}),
	)
})
