package noshow_test

import (
	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the agent context a copy through a link asks about once per folder (consensus panel Q15)", func() {
	dirs := []string{
		"docs", "docs/x", "a/b/c", ".claude", ".claude/skills", ".claude/skills/s", ".claude/skills/s/deep",
		".claude/rules", ".claude/rules/sub", ".github", ".github/instructions", ".github/instructions/x", ".agents",
		".agents/skills/x", "pkg/.claude", "pkg/.claude/rules", "pkg/.claude/rules/sub", "pkg/.claude/other",
		"pkg/.claude/skills", "pkg/.claude/skills/pdf", "pkg/.claude/skills/pdf/parts", "pkg/.claude/skills/.claude", "pkg/.claude/skills/.claude/rules", ".claude/skills/s/.claude/skills",
		".codex", ".codex/x", ".pi/skills", "packages/a", "tests", "x/.claude/rules/y",
	}
	names := []string{
		"AGENTS.md", "CLAUDE.md", "SKILL.md", "notes.txt", "skills", "pdf", "x.md", "a.instructions.md", "README.md", "rules",
		".claude", "settings.json", "GEMINI.md", "AGENTS.override.md", "copilot-instructions.md",
	}

	// eachPath calls check with every folder and name pair, and the path they make.
	eachPath := func(check func(dir, name, path string)) {
		for _, dir := range dirs {
			for _, name := range names {
				check(dir, name, dir+"/"+name)
			}
		}
	}

	It("classifies every name below it as the folder itself would", func() {
		eachPath(func(dir, name, path string) {
			atDir, atContext := noshow.AgentFileUnder(dir, name)
			Expect(atContext).To(Equal(atDir), path)
		})
	})

	It("works out a child's context from its parent's as from the full path, so a copy never looks at the full path", func() {
		eachPath(func(dir, name, path string) {
			direct, derived, _, _ := noshow.ContextsUnder(dir, name)
			Expect(derived).To(Equal(direct), path)
		})
	})

	It("keeps whether a name below it is at or above an agent path, which decides a dangling link's notice", func() {
		eachPath(func(dir, name, path string) {
			_, _, above, aboveFromContext := noshow.ContextsUnder(dir, name)
			Expect(aboveFromContext).To(Equal(above), path)
		})
	})
})
