package evalharness

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// schemaProblems judges the expectations of each variant of a fixture with the manifest schema's validation (design
// section 11): every expected finding is a fire row of its variant, so the caps on a fragment, the basis that every
// assertion needs and the duplicate and count rules apply to it as they apply to a manifest.
func (a antipattern) schemaProblems(languages []string) []string {
	var problems []string
	for _, variant := range []struct {
		name     string
		findings expectedFindings
	}{{"bad", a.Expect.Bad}, {"good", a.Expect.Good}} {
		manifest := evalmanifest.Manifest{SchemaVersion: "1", Language: languages}
		for i, finding := range variant.findings {
			manifest.Rows = append(manifest.Rows, finding.row(fmt.Sprintf("%s/%d (%s)", variant.name, i+1, finding.Subject)))
		}
		for _, problem := range manifest.Validate() {
			problems = append(problems, fmt.Sprintf("%s variant, %s", variant.name, problem))
		}
	}
	return problems
}

func (f expectedFinding) row(id string) evalmanifest.Row {
	subject := f.Subject
	return evalmanifest.Row{
		RowID: id, RuleID: f.RuleID, Expect: evalmanifest.Fire, Path: f.Path, Subject: &subject,
		Count: f.Count, Confidence: f.Confidence, Recommendation: f.Recommendation, Basis: f.Basis,
	}
}

func joinProblems(problems []string) string { return strings.Join(problems, "; ") }
