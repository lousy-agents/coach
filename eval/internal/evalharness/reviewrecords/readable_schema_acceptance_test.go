package reviewrecords_test

import (
	"encoding/json"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// undescribed lists the properties under a schema node that carry no description.
func undescribed(node any, path string) []string {
	var missing []string
	switch node := node.(type) {
	case []any:
		for _, child := range node {
			missing = append(missing, undescribed(child, path)...)
		}
	case document:
		properties, _ := node["properties"].(document)
		_, isType := node["type"]
		for name, property := range properties {
			if text, _ := property.(document)["description"].(string); isType && text == "" {
				missing = append(missing, path+"."+name)
			}
		}
		for key, child := range node {
			missing = append(missing, undescribed(child, path+"."+key)...)
		}
	}
	return missing
}

var _ = Describe("the published formats of the review study", func() {
	DescribeTable("describe every field for a reader outside the project (R16)", func(schemaPath string) {
		data, err := os.ReadFile(schemaPath)
		Expect(err).NotTo(HaveOccurred())
		var schema document
		Expect(json.Unmarshal(data, &schema)).To(Succeed())
		Expect(schema).To(HaveKey("description"))

		Expect(undescribed(schema, "")).To(BeEmpty())
	},
		Entry("the raw record", "raw_record.schema.json"),
		Entry("the grades", "grades.schema.json"),
		Entry("the ledger's run", "../review_study_run.schema.json"),
	)
})
