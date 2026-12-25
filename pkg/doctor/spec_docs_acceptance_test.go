package doctor_test

import (
	"os"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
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

	It("gives doctor/broken-reference a reference entry with the fixed headings, its source and the date it was checked (AC-8.3, AC-10.3)", func() {
		body, err := os.ReadFile("../../docs/doctor/rules/broken-reference.md")
		Expect(err).NotTo(HaveOccurred())
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		at := slices.IndexFunc(spec.Criteria, func(c doctor.SpecCriterion) bool { return c.ID == brokenReference })
		Expect(at).To(BeNumerically(">=", 0))
		source := spec.Criteria[at].Source

		for _, term := range []string{"# `doctor/broken-reference`", "## What it checks", "## Why it matters", "## How to fix",
			"## Source and date checked", "## What the fixture shows", source.URL, source.Checked} {
			Expect(string(body)).To(ContainSubstring(term))
		}
	})
})
