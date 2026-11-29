package evalmanifest

import (
	"fmt"
	"strings"
)

var (
	expects     = []Expect{Fire, MustNotFire, KnownMiss, Contested}
	rowKinds    = []string{"seeded", "twin", "near_miss", "lookalike_na", "trap", "edge_allowed", "edge_forbidden", "edge_required"}
	scopes      = []string{"file", "function"}
	seedMethods = []string{"mutation", "real_fix"}
)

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
	if !containsExpect(r.Expect) {
		problems = append(problems, Problem{Row: name, Field: "expect", Message: fmt.Sprintf("%q is not one of %s", r.Expect, joinExpects())})
	}
	return problems
}

func (r Row) shapeProblems(name string, ids map[string]bool) []Problem {
	var problems []Problem
	problems = append(problems, enumProblem(name, "row_kind", r.RowKind, rowKinds)...)
	problems = append(problems, enumProblem(name, "scope", r.Scope, scopes)...)
	problems = append(problems, enumProblem(name, "seed_method", r.SeedMethod, seedMethods)...)
	problems = append(problems, r.subjectProblems(name)...)
	problems = append(problems, r.linesProblems(name)...)
	problems = append(problems, r.twinProblems(name, ids)...)
	return problems
}

// enumProblem checks an optional field: an empty value is absent, anything else must be one of allowed.
func enumProblem(name, field, value string, allowed []string) []Problem {
	if value == "" || contains(allowed, value) {
		return nil
	}
	return []Problem{{Row: name, Field: field, Message: fmt.Sprintf("%q is not one of %s", value, strings.Join(allowed, ", "))}}
}

func (r Row) subjectProblems(name string) []Problem {
	if r.Scope == "function" && (r.Subject == nil || strings.TrimSpace(*r.Subject) == "") {
		return []Problem{{Row: name, Field: "subject", Message: "a function-scope row names the function"}}
	}
	return nil
}

func (r Row) linesProblems(name string) []Problem {
	if r.Lines == nil {
		return nil
	}
	if len(r.Lines) != 2 || r.Lines[0] < 1 || r.Lines[0] > r.Lines[1] {
		return []Problem{{Row: name, Field: "lines", Message: "must be [first, last] with 1 <= first <= last"}}
	}
	return nil
}

func (r Row) twinProblems(name string, ids map[string]bool) []Problem {
	switch {
	case r.TwinOf == nil && r.RowKind == "twin":
		return []Problem{{Row: name, Field: "twin_of", Message: "a twin row names the row it is the twin of"}}
	case r.TwinOf == nil:
		return nil
	case *r.TwinOf == r.RowID || !ids[*r.TwinOf]:
		return []Problem{{Row: name, Field: "twin_of", Message: fmt.Sprintf("%q is not another row of this manifest", *r.TwinOf)}}
	}
	return nil
}

func (r Row) languageProblems(name string, manifestLanguages []string) []Problem {
	if r.Language == "" {
		if len(manifestLanguages) > 1 {
			return []Problem{{Row: name, Field: "language", Message: "a manifest with several languages names the language of each row"}}
		}
		return nil
	}
	if !contains(languages, r.Language) || !contains(manifestLanguages, r.Language) {
		return []Problem{{Row: name, Field: "language", Message: fmt.Sprintf("%q is not one of this manifest's languages (%s)", r.Language, strings.Join(manifestLanguages, ", "))}}
	}
	return nil
}

func containsExpect(expect Expect) bool {
	for _, allowed := range expects {
		if expect == allowed {
			return true
		}
	}
	return false
}

func joinExpects() string {
	names := make([]string, len(expects))
	for i, expect := range expects {
		names[i] = string(expect)
	}
	return strings.Join(names, ", ")
}
