package evalmanifest

import (
	"fmt"
	"strings"
)

var confidences = []string{"low", "medium", "high"}

// assertionProblems judges the fields that grade a reported finding: count, confidence and a recommendation assertion.
// Only a fire row reports a finding to grade, and each assertion needs a basis (design section 6, item 5).
func (r Row) assertionProblems(name string) []Problem {
	asserted := r.assertedFields()
	switch {
	case len(asserted) == 0:
		return r.basisFormatProblems(name)
	case r.Expect != Fire:
		return r.misplacedAssertions(name, asserted)
	}
	var problems []Problem
	problems = append(problems, r.countProblems(name)...)
	problems = append(problems, r.confidenceProblems(name)...)
	problems = append(problems, r.recommendationProblems(name)...)
	problems = append(problems, r.basisProblems(name, asserted)...)
	return problems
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
