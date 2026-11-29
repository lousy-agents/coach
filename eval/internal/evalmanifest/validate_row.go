package evalmanifest

import (
	"fmt"
	"strings"
)

var expects = []Expect{Fire, MustNotFire, KnownMiss, Contested}

func (r Row) problems(name string, ids map[string]bool) []Problem {
	var problems []Problem
	problems = append(problems, r.identityProblems(name)...)
	problems = append(problems, r.shapeProblems(name, ids)...)
	problems = append(problems, r.assertionProblems(name)...)
	return problems
}

func (r Row) identityProblems(name string) []Problem {
	var problems []Problem
	for _, required := range []struct{ field, value string }{{"row_id", r.RowID}, {"rule_id", r.RuleID}, {"path", r.Path}} {
		if strings.TrimSpace(required.value) == "" {
			problems = append(problems, Problem{Row: name, Field: required.field, Message: "is required"})
		}
	}
	return append(problems, r.expectProblems(name)...)
}

func (r Row) expectProblems(name string) []Problem {
	for _, allowed := range expects {
		if r.Expect == allowed {
			return nil
		}
	}
	return []Problem{{Row: name, Field: "expect", Message: fmt.Sprintf("%q is not one of %s", r.Expect, joinExpects())}}
}

func joinExpects() string {
	names := make([]string, len(expects))
	for i, expect := range expects {
		names[i] = string(expect)
	}
	return strings.Join(names, ", ")
}
