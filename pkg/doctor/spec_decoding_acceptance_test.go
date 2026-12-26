package doctor_test

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	presenceMethod  = "inventory.fileExists"
	edgeMethod      = "inventory.edgePresent"
	referenceMethod = "inventory.brokenReference"
	specFileCatalog = "catalog.json"
)

var specFileNames = []string{
	"assumptions.json",
	"catalog.json", "check-methods.json", "criteria.json", "harnesses.json", "limits.json", "skips.json", "version.json",
}

var _ = Describe("decoding a spec file strictly (AC-8.1)", func() {
	var tree fstest.MapFS

	BeforeEach(func() {
		tree = embeddedSpecTree()
	})

	DescribeTable("names the file and the field of an unknown field at the top level", func(name string) {
		editSpecFile(tree, name, func(doc map[string]any) { doc["surprise_field"] = true })

		err := loadSpecError(tree)

		Expect(err).To(MatchError(And(ContainSubstring("spec/"+name), ContainSubstring(`"surprise_field"`))))
	}, specFileEntries())

	DescribeTable("names the file and the field of an unknown field inside a list entry", func(name, key string) {
		editSpecFile(tree, name, func(doc map[string]any) { listAt(doc, key, 0)["surprise_field"] = 1 })

		err := loadSpecError(tree)

		Expect(err).To(MatchError(And(ContainSubstring("spec/"+name), ContainSubstring(`"surprise_field"`))))
	},
		Entry("a catalog location", specFileCatalog, "locations"),
		Entry("a nested instruction file", specFileCatalog, "nested_instruction_files"),
		Entry("a check method", "check-methods.json", "check_methods"),
		Entry("a criterion", "criteria.json", "criteria"),
		Entry("a harness", "harnesses.json", "harnesses"),
		Entry("a parent and child directory pair", "skips.json", "parent_child_directories"),
	)

	It("names the file and the field of an unknown field inside a criterion's check_args", func() {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			firstCriterion(doc)["check_args"].(map[string]any)["surprise_field"] = 1
		})

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/criteria.json"),
			ContainSubstring("check_args"), ContainSubstring(`"surprise_field"`))))
	})

	It("names the file and the field of an unknown field inside a criterion's source", func() {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			firstCriterion(doc)["source"].(map[string]any)["surprise_field"] = 1
		})

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/criteria.json"),
			ContainSubstring(`"surprise_field"`))))
	})

	It("refuses a field spelled in another case, which a case-insensitive decoder would accept", func() {
		editSpecFile(tree, "version.json", func(doc map[string]any) {
			doc["Spec_Version"] = doc["spec_version"]
			delete(doc, "spec_version")
		})

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/version.json"),
			ContainSubstring(`"Spec_Version" is not lower-case ASCII snake_case`))))
	})

	It("refuses a key given twice, which a plain decoder resolves silently", func() {
		tree["spec/version.json"] = &fstest.MapFile{Data: []byte(`{"spec_version": "1.0.0", "spec_version": "2.0.0"}`)}

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/version.json"),
			ContainSubstring(`duplicate key "spec_version"`))))
	})

	It("refuses data after the top-level value", func() {
		tree["spec/version.json"] = &fstest.MapFile{Data: []byte(`{"spec_version": "0.2.0"} {}`)}

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("spec/version.json")))
	})

	It("refuses a file that is not JSON", func() {
		tree["spec/limits.json"] = &fstest.MapFile{Data: []byte("max_depth: 10\n")}

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("spec/limits.json")))
	})

	It("refuses a field of the wrong type, naming it", func() {
		editSpecFile(tree, "criteria.json", func(doc map[string]any) { firstCriterion(doc)["blocking"] = "yes" })

		Expect(loadSpecError(tree)).To(MatchError(And(ContainSubstring("spec/criteria.json"),
			ContainSubstring("blocking"))))
	})

	It("ignores a file under spec/ that no decoder reads, so a stray file in a local build cannot break Run", func() {
		tree["spec/.DS_Store"] = &fstest.MapFile{Data: []byte{0, 1, 2}}

		Expect(loadSpecError(tree)).NotTo(HaveOccurred())
	})

	DescribeTable("refuses a missing spec file, naming it", func(name string) {
		delete(tree, specDir+"/"+name)

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("spec/" + name)))
	}, specFileEntries())
})

func specFileEntries() []TableEntry {
	entries := make([]TableEntry, 0, len(specFileNames))
	for _, name := range specFileNames {
		entries = append(entries, Entry(name, name))
	}
	return entries
}
