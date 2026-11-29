package evalharness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

const (
	statusCovered    = "covered"
	statusNotCovered = "not_covered"
)

// expectedFinding is one signal a scan of a variant must report: its rule, the file it is in and its subject. Count,
// when it is set, is the exact number of signals the scan reports for that rule, path and subject; without it the
// finding is expected one or more times. Confidence and Recommendation, when set, are what every such signal must
// carry, and Basis is the published definition they come from. They are the fields of a fire row of the manifest
// schema (design section 11), under the same names.
type expectedFinding struct {
	RuleID         string                                `json:"rule_id"`
	Path           string                                `json:"path"`
	Subject        string                                `json:"subject"`
	Count          *int                                  `json:"count,omitempty"`
	Confidence     *string                               `json:"confidence,omitempty"`
	Recommendation *evalmanifest.RecommendationAssertion `json:"recommendation,omitempty"`
	Basis          string                                `json:"basis,omitempty"`
}

// findingKey is what identifies a finding apart from how many times it is reported.
type findingKey struct{ RuleID, Path, Subject string }

func (f expectedFinding) key() findingKey { return findingKey{f.RuleID, f.Path, f.Subject} }

// UnmarshalJSON refuses a member the schema does not define: a misspelt confidence would otherwise be ignored, and the
// finding would pass without being graded on it.
func (f *expectedFinding) UnmarshalJSON(data []byte) error {
	type plain expectedFinding
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var decoded plain
	if err := decoder.Decode(&decoded); err != nil {
		return err
	}
	*f = expectedFinding(decoded)
	return nil
}

// expectedFindings is a list of findings, or the string "none" for an empty one.
type expectedFindings []expectedFinding

func (f *expectedFindings) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte(`"none"`)) {
		*f = nil
		return nil
	}
	var list []expectedFinding
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf(`must be a list of {rule_id, path, subject} or "none": %v`, err)
	}
	*f = list
	return nil
}

// antipattern is one fixture's expect.json.
type antipattern struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"`
	Seed   string `json:"seed"`
	Status string `json:"status"`
	Note   string `json:"note"`
	// RuleID is the rule of the CLI contract that a known miss (status not_covered) is a miss of, so that eval-detection can attribute it.
	RuleID string `json:"rule_id,omitempty"`
	// Language is the languages of the fixture, as the manifest schema names them; absent means Go, which is what every fixture was before it.
	Language *[]string `json:"language,omitempty"`
	// ExpectIncomplete says that the bad variant's scan is expected to be incomplete: the incomplete scan is the point.
	ExpectIncomplete bool `json:"expect_incomplete"`
	Expect           struct {
		Bad  expectedFindings `json:"bad"`
		Good expectedFindings `json:"good"`
		// Fire is the findings the one variant of a fixture without a bad and good pair reports.
		Fire expectedFindings `json:"fire"`
	} `json:"expect"`
	// written is the members of expect the file has, which tells an empty list from an absent one.
	written map[string]bool
	dir     string
}

// loadAntipattern reads and checks the expect.json of the fixture in dir. Its basis pointers into docs/ are looked up in
// the checkout at repo.
func loadAntipattern(dir, repo string) (antipattern, error) {
	name := filepath.Base(dir)
	content, err := os.ReadFile(filepath.Join(dir, "expect.json"))
	if err != nil {
		return antipattern{}, fmt.Errorf("fixture %s: no expect.json: %v", name, err)
	}
	var fixture antipattern
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		return antipattern{}, fmt.Errorf("fixture %s: expect.json is not valid: %v", name, err)
	}
	if fixture.ID != name {
		return antipattern{}, fmt.Errorf("fixture %s: expect.json has id %q, which is not the directory's name", name, fixture.ID)
	}
	if fixture.Status != statusCovered && fixture.Status != statusNotCovered {
		return antipattern{}, fmt.Errorf("fixture %s: status %q must be %s or %s", name, fixture.Status, statusCovered, statusNotCovered)
	}
	fixture.written = writtenExpectations(content)
	if err := fixture.ruleIDProblem(); err != nil {
		return antipattern{}, fmt.Errorf("fixture %s: %v", name, err)
	}
	if err := fixture.variantProblem(); err != nil {
		return antipattern{}, fmt.Errorf("fixture %s: %v", name, err)
	}
	if problems := append(fixture.schemaProblems(fixture.languages()), fixture.basisProblems(repo)...); len(problems) > 0 {
		return antipattern{}, fmt.Errorf("fixture %s: expect.json does not follow the manifest schema: %s", name, joinProblems(problems))
	}
	fixture.dir = dir
	return fixture, nil
}

// writtenExpectations is the members of the expect object of an expect.json that was already decoded.
func writtenExpectations(content []byte) map[string]bool {
	var parsed struct {
		Expect map[string]json.RawMessage `json:"expect"`
	}
	_ = json.Unmarshal(content, &parsed)
	written := map[string]bool{}
	for member := range parsed.Expect {
		written[member] = true
	}
	return written
}

// isFire is a fixture with one variant, fire/, in place of the bad and good pair.
func (a antipattern) isFire() bool { return a.written["fire"] }

func (a antipattern) variantProblem() error {
	switch {
	case a.isFire() && (a.written["bad"] || a.written["good"]):
		return fmt.Errorf("expect.json has a fire variant beside a bad or a good one; a fixture is fire or bad and good")
	case a.isFire() && a.Status != statusCovered:
		return fmt.Errorf("a fire fixture must be covered: a finding it cannot expect is a known miss, which has a bad variant that is silent")
	case a.isFire() && len(a.Expect.Fire) == 0:
		return fmt.Errorf("a fire fixture must expect at least one finding on its fire variant")
	case !a.isFire() && a.Status == statusCovered && len(a.Expect.Bad) == 0:
		return fmt.Errorf("a covered fixture must expect at least one finding on its bad variant")
	}
	return nil
}

// ruleIDProblem refuses a rule_id on a covered fixture, whose expected findings name their rules, and one that is none of the twelve rules.
func (a antipattern) ruleIDProblem() error {
	switch {
	case a.RuleID == "":
		return nil
	case a.Status != statusNotCovered:
		return fmt.Errorf("rule_id is for a known miss (status not_covered); a covered fixture names its rules in its expected findings")
	case !isContractRule(a.RuleID):
		return fmt.Errorf("rule_id %s is not a rule of the CLI contract", a.RuleID)
	}
	return nil
}
