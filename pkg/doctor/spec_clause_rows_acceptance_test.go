package doctor_test

import (
	"maps"
	"strings"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specEdit changes one spec file's decoded JSON in place.
type specEdit func(doc map[string]any)

func setCriterionField(field string, value any) specEdit {
	return func(doc map[string]any) { firstCriterion(doc)[field] = value }
}

func setCriterionArg(method, field string, value any) specEdit {
	return func(doc map[string]any) { criterionUsing(doc, method)["check_args"].(map[string]any)[field] = value }
}

func deleteCriterionArg(method, field string) specEdit {
	return func(doc map[string]any) { delete(criterionUsing(doc, method)["check_args"].(map[string]any), field) }
}

// repeatCriterion adds a copy of the first criterion that uses method, under id.
func repeatCriterion(method, id string) specEdit {
	return func(doc map[string]any) {
		again := maps.Clone(criterionUsing(doc, method))
		again["id"] = id
		doc["criteria"] = append(doc["criteria"].([]any), again)
	}
}

func setChecked(date string) specEdit {
	return func(doc map[string]any) { firstCriterion(doc)["source"].(map[string]any)["checked"] = date }
}

func setLocationField(id, field string, value any) specEdit {
	return func(doc map[string]any) { firstWhere(doc, "locations", "id", id)[field] = value }
}

func setListField(key string, index int, field string, value any) specEdit {
	return func(doc map[string]any) { listAt(doc, key, index)[field] = value }
}

func setTopField(field string, value any) specEdit {
	return func(doc map[string]any) { doc[field] = value }
}

func repeatListEntry(key string) specEdit {
	return func(doc map[string]any) { doc[key] = append(doc[key].([]any), listAt(doc, key, 0)) }
}

var _ = Describe("each validation clause of the spec (guard-clause rule)", func() {
	var tree fstest.MapFS

	BeforeEach(func() {
		tree = embeddedSpecTree()
	})

	DescribeTable("refuses a value that this clause alone rejects", func(file string, edit specEdit, want string) {
		editSpecFile(tree, file, edit)

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/"+file), ContainSubstring(want))))
	},
		Entry("a rule name that starts with a hyphen", "criteria.json", setCriterionField("id", "doctor/-broken"), "is not doctor/<kebab-case name>"),
		Entry("a rule name that ends with a hyphen", "criteria.json", setCriterionField("id", "doctor/broken-"), "is not doctor/<kebab-case name>"),
		Entry("a rule name with a double hyphen", "criteria.json", setCriterionField("id", "doctor/a--b"), "is not doctor/<kebab-case name>"),
		Entry("a presence path that is only a dot", "criteria.json", setCriterionArg(presenceMethod, "paths", []any{"."}), "paths holds a value that is not a repo path"),
		Entry("an edge rule with no edge_type", "criteria.json", deleteCriterionArg(edgeMethod, "edge_type"), "edge_type"),
		Entry("an edge rule with no malformed_reasons, which would read as every reason", "criteria.json", deleteCriterionArg(edgeMethod, "malformed_reasons"), "malformed_reasons is required"),
		Entry("an edge rule with empty malformed_reasons", "criteria.json", setCriterionArg(edgeMethod, "malformed_reasons", []any{}), "malformed_reasons is required"),
		Entry("an edge rule with to_harness, which the TypeScript doctor never read", "criteria.json", setCriterionArg(edgeMethod, "to_harness", "claude"), `"to_harness"`),
		Entry("a reference rule with no instruction_formats, which would read no file", "criteria.json", deleteCriterionArg(referenceMethod, "instruction_formats"), "instruction_formats is required"),
		Entry("a reference rule with an unknown instruction format", "criteria.json", setCriterionArg(referenceMethod, "instruction_formats", []any{"agents-md", "rst"}), "instruction_formats holds a value that is not a known format"),
		Entry("a second reference rule, which one read of each file could not serve", "criteria.json", repeatCriterion(referenceMethod, "doctor/broken-reference-again"), "only one rule may use inventory.brokenReference"),
		Entry("day 00", "criteria.json", setChecked("2026-01-00"), "source.checked"),
		Entry("29 February in a century year not divisible by 400", "criteria.json", setChecked("1900-02-29"), "source.checked"),
		Entry("31 September", "criteria.json", setChecked("2026-09-31"), "source.checked"),
		Entry("a slash where the second hyphen goes", "criteria.json", setChecked("2026-12/20"), "source.checked"),
		Entry("a slash where the first hyphen goes", "criteria.json", setChecked("2026/12-20"), "source.checked"),
		Entry("a signed month", "criteria.json", setChecked("2026-+1-20"), "source.checked"),
		Entry("month 00", "criteria.json", setChecked("2026-00-10"), "source.checked"),
		Entry("31 April", "criteria.json", setChecked("2026-04-31"), "source.checked"),
		Entry("31 November", "criteria.json", setChecked("2026-11-31"), "source.checked"),
		Entry("a catalog with no locations, which would make every run clean", "catalog.json", setTopField("locations", []any{}), "locations is required"),
		Entry("a catalog with no nested instruction files", "catalog.json", setTopField("nested_instruction_files", nil), "nested_instruction_files is required"),
		Entry("no skipped directories", "skips.json", setTopField("directory_names", []any{}), "directory_names is required"),
		Entry("no parent and child skips", "skips.json", setTopField("parent_child_directories", nil), "parent_child_directories is required"),
		Entry("a negative default limit", "limits.json", func(doc map[string]any) { doc["defaults"].(map[string]any)["max_edges"] = -1 }, "max_edges"),
		Entry("a check method with a blank description", "check-methods.json", setListField("check_methods", 0, "description", " "), "description is required"),
		Entry("a listed check method the library cannot run", "check-methods.json", func(doc map[string]any) {
			doc["check_methods"] = append(doc["check_methods"].([]any), map[string]any{"name": "inventory.guess", "description": "Guesses."})
		}, `check method "inventory.guess" is not one this version of the library runs`),
		Entry("a location id that is not kebab case", "catalog.json", setLocationField("skill-github", "id", "Skill_GitHub"), `id "Skill_GitHub" is not kebab-case`),
		Entry("a file_suffix that holds a separator", "catalog.json", setLocationField("instruction-copilot-scoped", "file_suffix", "a/b.md"), "is not part of one file name"),
		Entry("an unknown secondary construct", "catalog.json", setLocationField("agent-github", "secondary_constructs", []any{"widget"}), "secondary_constructs"),
		Entry("a secondary construct named twice", "catalog.json", setLocationField("agent-github", "secondary_constructs", []any{"instruction", "instruction"}), "secondary_constructs"),
		Entry("a secondary construct that repeats the primary", "catalog.json", setLocationField("agent-github", "secondary_constructs", []any{"agent"}), "secondary_constructs"),
		Entry("a location with no harness hints", "catalog.json", setLocationField("skill-github", "harness_hints", []any{}), "harness_hints is required"),
		Entry("a nested instruction file named twice", "catalog.json", repeatListEntry("nested_instruction_files"), "duplicate nested_instruction_files name"),
		Entry("a nested instruction file of an unknown format", "catalog.json", setListField("nested_instruction_files", 0, "instruction_format", "rst"), `instruction_format "rst"`),
		Entry("a harness named all, which applies_to_harness reserves", "harnesses.json", setListField("harnesses", 0, "name", "all"), "is not a kebab-case harness name"),
		Entry("a harness name that is not kebab case", "harnesses.json", setListField("harnesses", 0, "name", "Claude"), "is not a kebab-case harness name"),
		Entry("a harness with no primary indicators", "harnesses.json", setListField("harnesses", 0, "primary_indicators", []any{}), "primary_indicators is required"),
		Entry("a harness named twice", "harnesses.json", repeatListEntry("harnesses"), "duplicate harness"),
		Entry("a skipped directory named twice", "skips.json", setTopField("directory_names", []any{"dist", "dist"}), "directory_names"),
		Entry("a skip parent that holds a separator", "skips.json", setTopField("parent_child_directories", []any{map[string]any{"parent": "a/tests", "child": "fixtures"}}), "parent_child_directories"),
		Entry("a skip child that holds a separator", "skips.json", setTopField("parent_child_directories", []any{map[string]any{"parent": "tests", "child": "fixtures/x"}}), "parent_child_directories"),
	)

	DescribeTable("accepts a value at the edge of its allowed set", func(file string, edit specEdit) {
		editSpecFile(tree, file, edit)

		Expect(loadSpecError(tree)).NotTo(HaveOccurred())
	},
		Entry("a rule that applies to all harnesses", "criteria.json", setCriterionField("applies_to_harness", "all")),
		Entry("the info severity", "criteria.json", setCriterionField("severity", "info")),
		Entry("the glob-binding edge type", "criteria.json", setCriterionArg(edgeMethod, "edge_type", "glob-binding")),
		Entry("29 February in a century year divisible by 400", "criteria.json", setChecked("2000-02-29")),
		Entry("29 February in a leap year", "criteria.json", setChecked("2028-02-29")),
		Entry("30 September", "criteria.json", setChecked("2026-09-30")),
	)

	DescribeTable("refuses an object key that is not lower-case ASCII, which encoding/json would fold onto a field",
		func(key string) {
			body := `{"spec_version": "0.2.0", "` + key + `": "9.9.9"}`
			tree["spec/version.json"] = &fstest.MapFile{Data: []byte(body)}

			Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/version.json"),
				ContainSubstring("is not lower-case ASCII snake_case"))))
		},
		Entry("a long s (U+017F), which folds to s", "ſpec_version"),
		Entry("a Kelvin sign (U+212A), which folds to k", "\u212Aey"),
		Entry("a dotted capital I (U+0130)", "spec_versİon"),
		Entry("a hyphen", "spec-version"),
		Entry("an upper-case letter", "Spec_version"),
	)
})

var _ = Describe("the strict key check below the top level of a spec file (AC-8.1)", func() {
	var tree fstest.MapFS

	BeforeEach(func() {
		tree = embeddedSpecTree()
	})

	// Each row rewrites the first occurrence of a key in criteria.json, which sits in criteria[0], in its source or
	// in its check_args, so the check has to walk into nested objects to refuse it.
	DescribeTable("refuses a nested key given twice or outside lower-case ASCII", func(original, replacement, want string) {
		text := string(tree["spec/criteria.json"].Data)
		Expect(text).To(ContainSubstring(original))
		tree["spec/criteria.json"] = &fstest.MapFile{Data: []byte(strings.Replace(text, original, replacement, 1))}

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/criteria.json"), ContainSubstring(want))))
	},
		Entry("a duplicate key in a criterion", `"severity": "high"`, `"severity": "high", "severity": "info"`, `duplicate key "severity"`),
		Entry("a folding key in a criterion", `"severity": "high"`, `"severity": "high", "ſeverity": "info"`, `"ſeverity" is not lower-case ASCII`),
		Entry("an upper-case key in a criterion", `"severity": "high"`, `"Severity": "high"`, `"Severity" is not lower-case ASCII`),
		Entry("a duplicate key in a source", `"checked": "2026-12-20"`, `"checked": "2026-12-20", "checked": "2020-01-01"`, `duplicate key "checked"`),
		Entry("a folding key in a source", `"checked": "2026-12-20"`, `"checked": "2026-12-20", "\u212Aey": "x"`, `is not lower-case ASCII`),
		Entry("an upper-case key in a source", `"checked": "2026-12-20"`, `"Checked": "2026-12-20"`, `"Checked" is not lower-case ASCII`),
		Entry("a duplicate key in check_args", `"from_harness": "claude"`, `"from_harness": "claude", "from_harness": "copilot"`, `duplicate key "from_harness"`),
		Entry("a folding key in check_args", `"from_harness": "claude"`, `"from_harness": "claude", "ſrom": "x"`, `is not lower-case ASCII`),
		Entry("an upper-case key in check_args", `"from_harness": "claude"`, `"From_harness": "claude"`, `"From_harness" is not lower-case ASCII`),
	)

	It("refuses a duplicate key inside an object nested in a list", func() {
		text := string(tree["spec/catalog.json"].Data)
		original := `"name": "CLAUDE.md"`
		Expect(text).To(ContainSubstring(original))
		tree["spec/catalog.json"] = &fstest.MapFile{Data: []byte(strings.Replace(text, original, original+`, "name": "x.md"`, 1))}

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring(`duplicate key "name"`)))
	})
})
