package findingmatch

import "github.com/lousy-agents/coach/eval/internal/evalmanifest"

// Finding is one problem a review reported. Line is 0 when the review named none.
type Finding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Category string `json:"category"`
	Sentence string `json:"sentence"`
}

// Rules are the protocol's fixed tables: the category each Coach rule gets, and the categories each class accepts.
type Rules struct {
	CoachRuleCategory  map[string]string   `json:"coach_rule_to_category"`
	AcceptedCategories map[string][]string `json:"accepted_categories"`
}

// MarkKind says what a finding turned out to be about.
type MarkKind string

const (
	Matched     MarkKind = "matched"
	PreExisting MarkKind = "pre_existing"
	// Unconfirmed is a finding about nothing the study knows of, which does not mean that it is false.
	Unconfirmed MarkKind = "unconfirmed"
)

// Mark is the decision on one finding. Problem and CategoryAgrees are set only for a match.
type Mark struct {
	Kind           MarkKind
	Problem        string
	CategoryAgrees bool
}

// Match marks each finding, in order.
func Match(rules Rules, key evalmanifest.ReviewKey, located Located, findings []Finding) []Mark {
	return make([]Mark, len(findings))
}

// GapRate is the share of the key's planted problems that no finding reported, and false for a key without problems.
func GapRate(key evalmanifest.ReviewKey, marks []Mark, requireCategory bool) (float64, bool) {
	return 0, false
}
