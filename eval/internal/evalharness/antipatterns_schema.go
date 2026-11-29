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
	if len(languages) > 1 {
		problems = append(problems, "language: a fixture is scanned as one language, but lists "+strings.Join(languages, ", "))
	}
	for _, variant := range []struct {
		name     string
		findings expectedFindings
	}{{"bad", a.Expect.Bad}, {"good", a.Expect.Good}, {"fire", a.Expect.Fire}} {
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

// languages is what the fixture declares, or Go when it declares none.
func (a antipattern) languages() []string {
	if a.Language == nil {
		return []string{"go"}
	}
	return *a.Language
}

// scanLanguage is the one language a fixture is scanned as, and whether it declares exactly one.
func (a antipattern) scanLanguage() (string, bool) {
	if len(a.languages()) != 1 {
		return "", false
	}
	return a.languages()[0], true
}
