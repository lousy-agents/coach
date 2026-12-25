package doctor_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const specDocPath = "../../docs/doctor/spec.md"

var _ = Describe("the spec documentation", func() {
	var doc string

	BeforeEach(func() {
		body, err := os.ReadFile(specDocPath)
		Expect(err).NotTo(HaveOccurred())
		doc = string(body)
	})

	It("defines the catalog matching semantics (AC-8.2)", func() {
		Expect(doc).To(ContainSubstring("## Catalog matching"))
		for _, term := range []string{"`exact`", "`directory-prefix`", "`file_suffix`", "`include_subdirectories`",
			"case-sensitive", "`/` is the only separator", "`\\`", "defaults to `.md`", "`.claude/rules/`"} {
			Expect(doc).To(ContainSubstring(term))
		}
	})

	It("states which harness a file belongs to in the TypeScript doctor's order, and when a harness is in use (AC-8.2)", func() {
		for _, term := range []string{"`.github/skills/x/CLAUDE.md` belongs to `claude`",
			"`.github/instructions/README.md` belongs to no harness", "### When a harness is in use",
			"never puts Copilot or Codex in use"} {
			Expect(doc).To(ContainSubstring(term))
		}
	})

	It("states the spec_version bump rules and how to record a bump (AC-8.5, AC-8.6)", func() {
		for _, term := range []string{"## Versioning", "Major", "Minor", "Patch", "spec-digests.json"} {
			Expect(doc).To(ContainSubstring(term))
		}
	})

	It("describes every spec file", func() {
		for _, name := range specFileNames {
			Expect(doc).To(ContainSubstring("`" + name + "`"))
		}
	})
})
