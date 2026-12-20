package doctor_test

import (
	"slices"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("validating the decoded spec", func() {
	var tree fstest.MapFS

	BeforeEach(func() {
		tree = embeddedSpecTree()
	})

	When("a criterion leaves out a required value", func() {
		DescribeTable("names the criterion and the field", func(field string) {
			editSpecFile(tree, "criteria.json", func(doc map[string]any) { delete(firstCriterion(doc), field) })

			Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/criteria.json"),
				ContainSubstring("doctor/"), ContainSubstring(field))))
		},
			Entry("blocking, which would otherwise read as false (AC-2.9)", "blocking"),
			Entry("rule_version", "rule_version"),
			Entry("severity", "severity"),
			Entry("applies_to_harness", "applies_to_harness"),
			Entry("description", "description"),
			Entry("check_method", "check_method"),
			Entry("check_args", "check_args"),
			Entry("source", "source"),
		)

		DescribeTable("names the criterion and the source field (AC-8.9)", func(field string) {
			editSpecFile(tree, "criteria.json", func(doc map[string]any) {
				delete(firstCriterion(doc)["source"].(map[string]any), field)
			})

			Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("doctor/"), ContainSubstring("source."+field))))
		},
			Entry("the vendor documentation URL", "url"),
			Entry("the date checked", "checked"),
		)
	})

	DescribeTable("refuses a criterion value outside its allowed set", func(field string, value any, want string) {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) { firstCriterion(doc)[field] = value })

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/criteria.json"), ContainSubstring(want))))
	},
		Entry("an id outside the doctor/ namespace", "id", "acme/rule", "doctor/"),
		Entry("an id with no name", "id", "doctor/", "id"),
		Entry("an id that is not kebab case", "id", "doctor/Broken_Import", "id"),
		Entry("a rule_version below 1", "rule_version", 0, "rule_version"),
		Entry("an unknown severity", "severity", "urgent", "severity"),
		Entry("an unknown harness", "applies_to_harness", "notepad", "applies_to_harness"),
		Entry("a blank description", "description", "  ", "description"),
		Entry("a check method no list names", "check_method", "inventory.guess", "inventory.guess"),
	)

	DescribeTable("refuses a source that cannot be followed or dated (AC-8.9)", func(field, value string) {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			firstCriterion(doc)["source"].(map[string]any)[field] = value
		})

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("source." + field)))
	},
		Entry("a plain-http URL", "url", "http://example.com/docs"),
		Entry("a URL with no host", "url", "https:///docs"),
		Entry("a relative URL", "url", "docs/memory"),
		Entry("a date with no day", "checked", "2026-12"),
		Entry("a date that does not exist", "checked", "2026-02-30"),
		Entry("a 29 February outside a leap year", "checked", "2026-02-29"),
		Entry("a month 13", "checked", "2026-13-01"),
		Entry("a date with a time", "checked", "2026-12-20T10:00:00Z"),
	)

	It("accepts 29 February in a leap year", func() {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			firstCriterion(doc)["source"].(map[string]any)["checked"] = "2028-02-29"
		})

		Expect(loadSpecError(tree)).NotTo(HaveOccurred())
	})

	It("refuses two criteria with one id", func() {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			listAt(doc, "criteria", 1)["id"] = firstCriterion(doc)["id"]
		})

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("duplicate")))
	})

	When("the check-method list and the rules disagree (AC-8.4)", func() {
		It("names a listed method no rule uses", func() {
			editSpecFile(tree, "criteria.json", func(doc map[string]any) {
				doc["criteria"] = slices.DeleteFunc(doc["criteria"].([]any), func(c any) bool {
					return c.(map[string]any)["check_method"] == "inventory.externalImport"
				})
			})

			Expect(loadSpecError(tree)).To(MatchError(
				`spec/check-methods.json: check method "inventory.externalImport" is unused: no rule in criteria.json uses it`))
		})

		It("names a method a rule uses that the list leaves out", func() {
			editSpecFile(tree, "check-methods.json", func(doc map[string]any) {
				methods := doc["check_methods"].([]any)
				doc["check_methods"] = slices.DeleteFunc(methods, func(m any) bool {
					return m.(map[string]any)["name"] == "inventory.externalImport"
				})
			})

			Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("inventory.externalImport")))
		})

		It("refuses a method listed twice", func() {
			editSpecFile(tree, "check-methods.json", func(doc map[string]any) {
				doc["check_methods"] = append(doc["check_methods"].([]any), listAt(doc, "check_methods", 0))
			})

			Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("duplicate")))
		})
	})

	DescribeTable("refuses check_args that do not fit their method", func(method, field string, value any, want string) {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			criterionUsing(doc, method)["check_args"].(map[string]any)[field] = value
		})

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("check_args"), ContainSubstring(want))))
	},
		Entry("a presence rule for an unknown harness", presenceMethod, "harness", "notepad", "harness"),
		Entry("a presence rule with no paths", presenceMethod, "paths", []any{}, "paths"),
		Entry("a presence path with a backslash", presenceMethod, "paths", []any{`docs\CLAUDE.md`}, "paths"),
		Entry("a presence path with a dot-dot segment", presenceMethod, "paths", []any{"../CLAUDE.md"}, "paths"),
		Entry("an absolute presence path", presenceMethod, "paths", []any{"/CLAUDE.md"}, "paths"),
		Entry("an edge rule from an unknown harness", "inventory.edgePresent", "from_harness", "notepad", "from_harness"),
		Entry("an edge rule to an unknown harness", "inventory.edgePresent", "to_harness", "notepad", "to_harness"),
		Entry("an unknown edge type", "inventory.edgePresent", "edge_type", "telepathy", "edge_type"),
		Entry("an unknown malformed reason", "inventory.edgePresent", "malformed_reasons", []any{"gone"}, "malformed_reasons"),
		Entry("a hard-link reason, which Phase 1 does not detect", "inventory.edgePresent", "malformed_reasons",
			[]any{"hard-link"}, "malformed_reasons"),
		Entry("an external-import rule from an unknown harness", "inventory.externalImport", "from_harness", "notepad",
			"from_harness"),
	)
})
