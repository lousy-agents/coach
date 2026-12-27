package doctor_test

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("validating the decoded catalog, harnesses, skips, limits and version", func() {
	var tree fstest.MapFS

	BeforeEach(func() {
		tree = embeddedSpecTree()
	})

	DescribeTable("refuses a catalog location that cannot be matched as documented (AC-8.2)",
		func(field string, value any, want string) {
			editSpecFile(tree, specFileCatalog, func(doc map[string]any) { listAt(doc, "locations", 0)[field] = value })

			Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/catalog.json"), ContainSubstring(want))))
		},
		Entry("an unknown match kind", "match", "glob", "match"),
		Entry("a path with a trailing slash", "path", ".github/skills/", "path"),
		Entry("a path with a leading slash", "path", "/.github/skills", "path"),
		Entry("a path with a ./ prefix", "path", "./.github/skills", "path"),
		Entry("a path with a backslash separator", "path", `.github\skills`, "path"),
		Entry("a path with an empty segment", "path", ".github//skills", "path"),
		Entry("an unknown construct", "primary_construct", "widget", "primary_construct"),
		Entry("an unknown harness hint", "harness_hints", []any{"notepad"}, "harness_hints"),
		Entry("an unknown instruction format", "instruction_format", "rst", "instruction_format"),
	)

	It("refuses a file_suffix on an exact location, where it has no meaning (AC-8.2)", func() {
		editSpecFile(tree, specFileCatalog, func(doc map[string]any) { firstExactLocation(doc)["file_suffix"] = ".md" })

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("file_suffix")))
	})

	It("refuses include_subdirectories on an exact location, where it has no meaning (AC-8.2)", func() {
		editSpecFile(tree, specFileCatalog, func(doc map[string]any) {
			firstExactLocation(doc)["include_subdirectories"] = true
		})

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("include_subdirectories")))
	})

	It("refuses two catalog locations with one id", func() {
		editSpecFile(tree, specFileCatalog, func(doc map[string]any) {
			listAt(doc, "locations", 1)["id"] = listAt(doc, "locations", 0)["id"]
		})

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("duplicate")))
	})

	It("refuses a nested instruction file name that holds a separator", func() {
		editSpecFile(tree, specFileCatalog, func(doc map[string]any) {
			listAt(doc, "nested_instruction_files", 0)["name"] = "docs/CLAUDE.md"
		})

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("nested_instruction_files")))
	})

	It("refuses a harness primary indicator that is not a repo path", func() {
		editSpecFile(tree, "harnesses.json", func(doc map[string]any) {
			listAt(doc, "harnesses", 0)["primary_indicators"] = []any{"../CLAUDE.md"}
		})

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("primary_indicators")))
	})

	It("refuses a skipped directory name that holds a separator, since skips match one segment", func() {
		editSpecFile(tree, "skips.json", func(doc map[string]any) { doc["directory_names"] = []any{"a/b"} })

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("directory_names")))
	})

	DescribeTable("refuses a default limit that is not positive", func(field string) {
		editSpecFile(tree, "limits.json", func(doc map[string]any) { doc["defaults"].(map[string]any)[field] = 0 })

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring(field)))
	},
		Entry(nil, "max_depth"), Entry(nil, "max_entries"), Entry(nil, "max_file_bytes"), Entry(nil, "max_edges"), Entry(nil, "max_ignore_steps"),
	)

	It("refuses an import hop limit that is not positive", func() {
		editSpecFile(tree, "limits.json", func(doc map[string]any) { doc["max_import_hops"] = 0 })

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("max_import_hops")))
	})

	DescribeTable("refuses a spec_version that is not MAJOR.MINOR.PATCH (AC-8.5)", func(version string) {
		editSpecFile(tree, "version.json", func(doc map[string]any) { doc["spec_version"] = version })

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("spec_version")))
	},
		Entry(nil, ""), Entry(nil, "1.0"), Entry(nil, "v1.0.0"), Entry(nil, "1.0.0-rc.1"), Entry(nil, "01.0.0"),
		Entry(nil, "1.0.0.0"), Entry(nil, "1.-1.0"), Entry(nil, "1.a.0"), Entry(nil, "1.0.99999999999999999999"),
	)
})
