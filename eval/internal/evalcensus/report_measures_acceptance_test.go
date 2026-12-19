package evalcensus_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalcensus"
)

// signalAt is a signal of any rule, at path, naming subject.
func signalAt(ruleID, path, subject string) map[string]any {
	return map[string]any{"rule_id": ruleID, "path": path, "subject": subject}
}

func measuresOf(report []byte) map[string]any {
	measures := evalcensus.MeasuresFromReport(report)
	if measures == nil {
		return nil
	}
	raw, err := json.Marshal(measures)
	Expect(err).NotTo(HaveOccurred())
	var decoded map[string]any
	Expect(json.Unmarshal(raw, &decoded)).To(Succeed())
	return decoded
}

var _ = Describe("the report measures a census records per repository", func() {
	When("the report holds findings of rules outside the corpus", func() {
		It("counts every finding, whatever its rule", func() {
			measures := measuresOf(findingsReport(
				signalAt("complexity.cognitive_complexity", "a.go", "f"),
				signalAt("some.other_rule", "b.go", "g"),
			))

			Expect(measures["findings"]).To(BeEquivalentTo(2))
		})
	})

	DescribeTable("a finding is outside vendor unless a path segment is vendor or node_modules",
		func(path string, outside int) {
			measures := measuresOf(findingsReport(signalAt("r", path, "f")))

			Expect(measures["outside_vendor"]).To(BeEquivalentTo(outside))
		},
		Entry("a plain source path", "src/a.go", 1),
		Entry("a top-level vendor directory", "vendor/x/y.go", 0),
		Entry("a nested vendor directory", "third_party/vendor/y.go", 0),
		Entry("a node_modules directory", "web/node_modules/p/i.js", 0),
		Entry("a file named for vendor in its stem", "src/vendor.go", 1),
		Entry("a directory that only contains the word", "src/vendors/y.go", 1),
	)

	When("some findings name no subject", func() {
		It("counts only the non-empty subjects, and shares each count over all findings", func() {
			measures := measuresOf(findingsReport(
				signalAt("r", "src/a.go", "f"),
				signalAt("r", "src/b.go", ""),
				signalAt("r", "vendor/c.go", "h"),
				signalAt("r", "vendor/d.go", ""),
			))

			Expect(measures).To(Equal(map[string]any{
				"findings": float64(4), "outside_vendor": float64(2), "naming_subject": float64(2),
				"outside_vendor_share": 0.5, "naming_subject_share": 0.5,
			}))
		})
	})

	When("the report holds no findings", func() {
		It("records the zero counts and no shares, never an all-clear", func() {
			measures := measuresOf(coachReport())

			Expect(measures).To(Equal(map[string]any{"findings": float64(0), "outside_vendor": float64(0), "naming_subject": float64(0)}))
		})
	})

	When("the report cannot be read", func() {
		It("has no measures", func() {
			Expect(evalcensus.MeasuresFromReport([]byte("not json"))).To(BeNil())
			Expect(evalcensus.MeasuresFromReport([]byte(`{"schema_version":"1"}`))).To(BeNil())
		})
	})
})
