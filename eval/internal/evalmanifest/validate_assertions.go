package evalmanifest

import (
	"fmt"
	"regexp"
	"strings"
)

// maxFragmentLength keeps a recommendation assertion to a fragment of the advice. A sentence copied whole is what Coach
// said, not what the published definition requires.
const maxFragmentLength = 80

var confidences = []string{"low", "medium", "high"}

// basisPattern accepts what a person can open and read: a Markdown document under docs/ (with an optional anchor), or an
// issue, each optionally followed by words. A run, a report, a census record or a source file of Coach is not a definition.
var basisPattern = regexp.MustCompile(`^(docs/[A-Za-z0-9_./-]+\.md(#[A-Za-z0-9_-]+)?|#[0-9]+)(\s.*)?$`)

// assertionProblems judges the fields that grade a reported finding: count, confidence and a recommendation assertion.
// Only a fire row reports a finding to grade, and each assertion needs a basis (design section 6, item 5).
func (r Row) assertionProblems(name string) []Problem {
	asserted := r.assertedFields()
	if len(asserted) == 0 {
		return r.basisFormatProblems(name)
	}
	if r.Expect != Fire {
		return r.misplacedAssertions(name, asserted)
	}
	var problems []Problem
	problems = append(problems, r.countProblems(name)...)
	problems = append(problems, r.confidenceProblems(name)...)
	problems = append(problems, r.recommendationProblems(name)...)
	if r.Basis == "" {
		problems = append(problems, Problem{Row: name, Field: "basis", Message: fmt.Sprintf("%s needs a basis: the published definition it is derived from, never Coach's output", strings.Join(asserted, ", "))})
	}
	return append(problems, r.basisFormatProblems(name)...)
}

func (r Row) assertedFields() []string {
	var fields []string
	if r.Count != nil {
		fields = append(fields, "count")
	}
	if r.Confidence != nil {
		fields = append(fields, "confidence")
	}
	if r.Recommendation != nil {
		fields = append(fields, "recommendation")
	}
	return fields
}

func (r Row) misplacedAssertions(name string, asserted []string) []Problem {
	problems := make([]Problem, len(asserted))
	for i, field := range asserted {
		problems[i] = Problem{Row: name, Field: field, Message: fmt.Sprintf("a %s row reports no finding to grade; only a fire row asserts on one", r.Expect)}
	}
	return problems
}

func (r Row) countProblems(name string) []Problem {
	if r.Count != nil && *r.Count < 1 {
		return []Problem{{Row: name, Field: "count", Message: "must be a whole number of at least 1; a row that expects nothing is must_not_fire"}}
	}
	return nil
}

func (r Row) confidenceProblems(name string) []Problem {
	if r.Confidence == nil || contains(confidences, *r.Confidence) {
		return nil
	}
	return []Problem{{Row: name, Field: "confidence", Message: fmt.Sprintf("%q is not one of %s", *r.Confidence, strings.Join(confidences, ", "))}}
}

func (r Row) recommendationProblems(name string) []Problem {
	if r.Recommendation == nil {
		return nil
	}
	fragments := append(append([]string{}, r.Recommendation.Contains...), r.Recommendation.Excludes...)
	if len(fragments) == 0 {
		return []Problem{{Row: name, Field: "recommendation", Message: "asserts nothing: give contains or excludes at least one fragment"}}
	}
	var problems []Problem
	for _, fragment := range fragments {
		switch {
		case strings.TrimSpace(fragment) == "":
			problems = append(problems, Problem{Row: name, Field: "recommendation", Message: "a fragment must not be empty"})
		case len(fragment) > maxFragmentLength:
			problems = append(problems, Problem{Row: name, Field: "recommendation", Message: fmt.Sprintf("a fragment is at most %d characters, not a whole sentence", maxFragmentLength)})
		}
	}
	return problems
}

func (r Row) basisFormatProblems(name string) []Problem {
	if r.Basis == "" || basisPattern.MatchString(r.Basis) {
		return nil
	}
	return []Problem{{Row: name, Field: "basis", Message: fmt.Sprintf("%q does not point at a published definition: use a docs/ Markdown path (with an optional #anchor) or an issue (#N)", r.Basis)}}
}
