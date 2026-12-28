package noshow_test

import (
	"regexp"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The schema is checked in two places. These specs run in CI and hold it to the Go types, constants and rules every
// report is made from. A spec in the eval module, which already requires a JSON Schema validator and which CI never
// runs, validates each expected report of the conformance suite with it.
var _ = Describe("the report's JSON Schema (AC-8.7)", func() {
	body, folder := newestSchema()
	schema := parseReportSchema(body)
	differences := func(schema reportSchema) []string {
		return schemaDifferences(schema, wireConstants(), schemaBounds(currentSpecVersion()))
	}

	It("is a draft 2020-12 schema", func() {
		Expect(schema).To(HaveKeyWithValue("$schema", "https://json-schema.org/draft/2020-12/schema"))
	})

	It("is the schema of the spec_version the library reports, in its folder, its address and the field itself", func() {
		version := currentSpecVersion()

		Expect(folder).To(Equal(version))
		Expect(schema["$id"]).To(Equal("https://raw.githubusercontent.com/lousy-agents/coach/main/pkg/noshow/schemas/" + version + "/report.schema.json"))
		Expect(fieldsOf(fieldsOf(schema["properties"])["spec_version"])).To(HaveKeyWithValue("const", version))
	})

	It("has the fields, types, required fields, enum values and bounds of the library, and describes every field", func() {
		Expect(differences(schema)).To(BeEmpty())
	})

	When("the schema and the library disagree", func() {
		DescribeTable("the difference is reported", func(old, replacement, want string) {
			Expect(string(body)).To(ContainSubstring(old))

			changed := parseReportSchema([]byte(strings.Replace(string(body), old, replacement, 1)))

			Expect(differences(changed)).To(ContainElement(ContainSubstring(want)))
		},
			Entry("a field under another name", `"overlay": {`, `"overlays": {`, "Inputs: the properties are"),
			Entry("a field that is not required", `"rule_id", "rule_version"`, `"rule_id"`, "Finding: the required fields are"),
			Entry("another type", `"link_facts": {"type": "boolean"`, `"link_facts": {"type": "string"`, "Inputs.link_facts: the type"),
			Entry("an enum value the library does not have", `"critical"`, `"fatal"`, "Severity: the enum"),
			Entry("a closed object left open", `"additionalProperties": false`, `"additionalProperties": true`, "additionalProperties"),
			Entry("a field with no description", `"overlay": {"type": "boolean", "description": "`, `"overlay": {"type": "boolean", "$comment": "`, "Inputs.overlay: has no description"),
			Entry("a shorter text than a rule may write", `"maxLength": 4096`, `"maxLength": 400`, "Finding.problem: the bounds"),
			Entry("a shorter text than the library copies", `"maxLength": 1024`, `"maxLength": 10`, "RepositoryText.text: the bounds"),
			Entry("a narrower rule id", `^[A-Za-z0-9][A-Za-z0-9._-]*(`, `^[a-z0-9][a-z0-9.-]*(`, "Finding.rule_id: the bounds"),
			Entry("a higher minimum", `"minimum": 0`, `"minimum": 1`, "the bounds"),
			Entry("no condition on an incomplete run", `"else": {`, `"$comment": {`, "Report: the bounds"),
			Entry("a notice code on the wrong side", `"scope-undecided"]}}`, `"cancelled"]}}`, "Notice: the bounds"),
			Entry("a bound the library does not have", `"overlay": {"type": "boolean"`, `"overlay": {"type": "boolean", "const": false`, "Inputs.overlay: the bounds"),
			Entry("an enum of another type", `"type": "string",
      "enum": ["critical"`, `"type": "integer",
      "enum": ["critical"`, "Severity: the type"),
			Entry("a type beside a reference", `"severity": {"$ref": "#/$defs/Severity"`, `"severity": {"type": "object", "$ref": "#/$defs/Severity"`, "Finding.severity: has type beside"),
			Entry("a column alone", `"end_column": ["start_column"]`, `"end_line": ["start_column"]`, "Range: the bounds"),
		)
	})

	Describe("its bounds on a custom rule's finding", func() {
		It("have the rule id pattern the library's own check has", func() {
			pattern := regexp.MustCompile(ruleIDPattern)
			for _, id := range idsAroundTheGrammar() {
				Expect(pattern.MatchString(id)).To(Equal(noshow.WellFormedRuleID(id)), "%q", id)
			}
		})

		DescribeTable("accept the least value the library accepts", func(field string, change func(finding *noshow.Finding, value int)) {
			least := schemaBounds("")[field]["minimum"].(int)
			finding := validCustomFinding()

			change(&finding, least)
			Expect(noshow.ContractBreaks("acme/check", finding)).To(BeEmpty())

			change(&finding, least-1)
			Expect(noshow.ContractBreaks("acme/check", finding)).NotTo(BeEmpty())
		},
			Entry(nil, "Finding.rule_version", func(f *noshow.Finding, value int) { f.RuleVersion = value }),
			Entry(nil, "Finding.related_locations_left_out", func(f *noshow.Finding, value int) { f.RelatedLocationsLeftOut = value }),
			Entry(nil, "Range.start_line", func(f *noshow.Finding, value int) { f.Range = &noshow.Range{StartLine: value, EndLine: 1} }),
		)

		It("accept every path the library accepts, and refuse an absolute one as it does", func() {
			pattern := regexp.MustCompile(pathPattern)
			for _, path := range []string{".", "a", "..a", `\a`, "a/b", " ", "C:/x", "é"} {
				Expect(noshow.ValidFindingPath(path) && pattern.MatchString(path)).To(BeTrue(), path)
			}
			for _, path := range []string{"", "/a"} {
				Expect(noshow.ValidFindingPath(path) || pattern.MatchString(path)).To(BeFalse(), path)
			}
		})

		It("fit the id and the fingerprint the library gives a finding, with and without a range", func() {
			report := runOnce(noshow.Input{FS: agentsTree("[a](gone.md)", fstest.MapFS{".codex/config.toml": file("")})})
			Expect(report.Findings).NotTo(BeEmpty())

			for _, finding := range report.Findings {
				Expect(finding.ID).To(MatchRegexp(findingIDPattern))
				Expect(finding.Fingerprint).To(MatchRegexp(fingerprintPattern.String()))
			}
		})
	})
})

func currentSpecVersion() string {
	spec, err := noshow.BuiltinSpec()
	Expect(err).NotTo(HaveOccurred())
	return spec.Version
}

// idsAroundTheGrammar are rule ids with every byte at the start and inside of a segment, and every odd use of "/".
func idsAroundTheGrammar() []string {
	ids := []string{"", "a", "/", "a/", "/a", "a//b", "a/b", "a/b/c", "a/b/", "Acme/x_y", "acme/No-TODO.v2"}
	for b := range 128 {
		if b != '\n' {
			ids = append(ids, string(rune(b))+"/a", "a/"+string(rune(b)), "a/b"+string(rune(b)), "a"+string(rune(b))+"/b")
		}
	}
	return ids
}

func validCustomFinding() noshow.Finding {
	return noshow.Finding{RuleVersion: 1, Severity: noshow.SeverityLow, Confidence: noshow.ConfidenceLow,
		Basis: noshow.BasisHeuristic, Path: "a.md", Problem: "p", Remediation: "r"}
}
