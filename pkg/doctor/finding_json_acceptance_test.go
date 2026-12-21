package doctor_test

import (
	"encoding/json"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const fullFindingJSON = `{
	"rule_id": "doctor/broken-reference",
	"rule_version": 2,
	"id": "doctor/broken-reference:CLAUDE.md:3",
	"fingerprint": "fp-1",
	"severity": "medium",
	"blocking": false,
	"confidence": "medium",
	"basis": "heuristic",
	"path": "CLAUDE.md",
	"range": {"start_line": 3, "end_line": 4},
	"subject": {"text": "docs/a.md", "truncated": false},
	"evidence": {"text": "[a](docs/a.md)", "truncated": true},
	"problem": "The link names a file that does not exist.",
	"remediation": "Point the link at an existing file.",
	"related_locations": [{"path": "AGENTS.md", "range": {"start_line": 7, "end_line": 7}}],
	"related_locations_left_out": 2
}`

var fullFinding = doctor.Finding{
	RuleID:           "doctor/broken-reference",
	RuleVersion:      2,
	ID:               "doctor/broken-reference:CLAUDE.md:3",
	Fingerprint:      "fp-1",
	Severity:         doctor.SeverityMedium,
	Blocking:         false,
	Confidence:       doctor.ConfidenceMedium,
	Basis:            doctor.BasisHeuristic,
	Path:             "CLAUDE.md",
	Range:            &doctor.Range{StartLine: 3, EndLine: 4},
	Subject:          doctor.RepositoryText{Text: "docs/a.md"},
	Evidence:         doctor.RepositoryText{Text: "[a](docs/a.md)", Truncated: true},
	Problem:          "The link names a file that does not exist.",
	Remediation:      "Point the link at an existing file.",
	RelatedLocations: []doctor.Location{{Path: "AGENTS.md", Range: &doctor.Range{StartLine: 7, EndLine: 7}}},

	RelatedLocationsLeftOut: 2,
}

var _ = Describe("a finding's JSON", func() {
	It("uses the report contract's snake_case field names and value spellings (D-4, plan §8)", func() {
		body, err := json.Marshal(fullFinding)

		Expect(err).NotTo(HaveOccurred())
		Expect(body).To(MatchJSON(fullFindingJSON))
	})

	It("leaves out range and related_locations for a file-level finding that aggregates nothing", func() {
		body, err := json.Marshal(doctor.Finding{RuleID: "doctor/x"})

		Expect(err).NotTo(HaveOccurred())
		Expect(string(body)).NotTo(ContainSubstring(`"range"`))
		Expect(string(body)).NotTo(ContainSubstring(`"related_locations"`))
		Expect(string(body)).To(ContainSubstring(`"related_locations_left_out":0`))
	})
})
