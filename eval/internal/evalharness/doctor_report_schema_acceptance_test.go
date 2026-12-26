package evalharness_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	doctorReportSchema  = "../../../pkg/doctor/schemas/0.12.0/report.schema.json"
	doctorExpectedFiles = "../../../pkg/doctor/conformance/testdata/cases/*/expected.json"
)

// pkg/doctor's schema is validated here because this module already requires a JSON Schema validator and the main
// module takes no new dependency. No workflow may run this module, so these specs are run by hand; the ones in
// pkg/doctor, which CI runs, hold the schema to the Go types, constants and bounds the reports are made from.
var _ = Describe("pkg/doctor's report schema (pkg/doctor AC-8.7)", func() {
	var schema *jsonschema.Schema

	BeforeEach(func() {
		var err error
		schema, err = jsonschema.NewCompiler().Compile(doctorReportSchema)
		Expect(err).NotTo(HaveOccurred())
	})

	It("validates every expected report of the conformance suite", func() {
		files, err := filepath.Glob(doctorExpectedFiles)
		Expect(err).NotTo(HaveOccurred())
		cases, err := filepath.Glob(filepath.Dir(doctorExpectedFiles))
		Expect(err).NotTo(HaveOccurred())
		Expect(files).NotTo(BeEmpty())
		Expect(files).To(HaveLen(len(cases)))

		for _, file := range files {
			Expect(schema.Validate(readReport(file))).To(Succeed(), file)
		}
	})

	DescribeTable("accepts what the library lets a custom rule write", func(field string, value any) {
		report := readReport("../../../pkg/doctor/conformance/testdata/cases/claude-md-excludes-unsupported/expected.json")

		first(report, "findings")[field] = value

		Expect(schema.Validate(report)).To(Succeed())
	},
		Entry("a rule id with capitals and an underscore", "rule_id", "Acme/x_y"),
		Entry("a problem of the longest length", "problem", strings.Repeat("x", 4096)),
	)

	DescribeTable("refuses a report that breaks the contract", func(breakReport func(report map[string]any)) {
		report := readReport("../../../pkg/doctor/conformance/testdata/cases/claude-md-excludes-unsupported/expected.json")
		Expect(schema.Validate(report)).To(Succeed())

		breakReport(report)

		Expect(schema.Validate(report)).NotTo(Succeed())
	},
		Entry("no spec_version", func(report map[string]any) { delete(report, "spec_version") }),
		Entry("a spec_version that is no version", func(report map[string]any) { report["spec_version"] = "next" }),
		Entry("another spec_version", func(report map[string]any) { report["spec_version"] = "0.0.0" }),
		Entry("a field the report does not have", func(report map[string]any) { report["extra"] = true }),
		Entry("null for an empty list", func(report map[string]any) { report["findings"] = nil }),
		Entry("complete beside a cause of incompleteness", func(report map[string]any) { report["complete"] = true }),
		Entry("incomplete with no cause", func(report map[string]any) { report["incomplete_causes"] = []any{} }),
		Entry("a notice whose code and incomplete disagree", func(report map[string]any) { first(report, "notices")["incomplete"] = false }),
		Entry("a notice code the library never gives", func(report map[string]any) { first(report, "notices")["code"] = "broken" }),
		Entry("a harness assumption with no version", func(report map[string]any) {
			delete(first(report["inputs"].(map[string]any), "harness_assumptions"), "version")
		}),
		Entry("a finding with no remediation", func(report map[string]any) { delete(first(report, "findings"), "remediation") }),
		Entry("a rule id with no namespace", func(report map[string]any) { first(report, "findings")["rule_id"] = "import" }),
		Entry("a fingerprint of another length", func(report map[string]any) { first(report, "findings")["fingerprint"] = "c47d" }),
		Entry("line 0", func(report map[string]any) {
			first(report, "findings")["range"].(map[string]any)["start_line"] = json.Number("0")
		}),
		Entry("one column without the other", func(report map[string]any) {
			delete(first(report, "findings")["range"].(map[string]any), "end_column")
		}),
		Entry("an absolute path", func(report map[string]any) { first(report, "findings")["path"] = "/home/me/CLAUDE.md" }),
	)
})

func readReport(path string) map[string]any {
	GinkgoHelper()
	file, err := os.Open(path)
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	report, err := jsonschema.UnmarshalJSON(file)
	Expect(err).NotTo(HaveOccurred())
	return report.(map[string]any)
}

func first(report map[string]any, list string) map[string]any {
	return report[list].([]any)[0].(map[string]any)
}
