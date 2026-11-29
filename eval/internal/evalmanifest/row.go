package evalmanifest

// Expect is what a row asserts about Coach's report at its place.
type Expect string

// The row kinds of design section 11.
const (
	// Fire: Coach reports the rule at the row's place.
	Fire Expect = "fire"
	// MustNotFire: Coach reports nothing for the rule at the row's place.
	MustNotFire Expect = "must_not_fire"
	// KnownMiss: a shape Coach does not cover; if it fires, the suite says to promote the row.
	KnownMiss Expect = "known_miss"
	// Contested: no assertion.
	Contested Expect = "contested"
)

// RecommendationAssertion asserts on the advice of a finding by fragments of it, never by the whole sentence.
type RecommendationAssertion struct {
	// Contains are fragments the recommendation must hold.
	Contains []string `json:"contains,omitempty"`
	// Excludes are fragments the recommendation must not hold.
	Excludes []string `json:"excludes,omitempty"`
}

// Row is one expectation of a manifest.
type Row struct {
	RowID   string  `json:"row_id"`
	RuleID  string  `json:"rule_id"`
	Expect  Expect  `json:"expect"`
	RowKind string  `json:"row_kind,omitempty"`
	Scope   string  `json:"scope,omitempty"`
	Path    string  `json:"path"`
	Subject *string `json:"subject,omitempty"`
	Lines   []int   `json:"lines,omitempty"`
	Shape   string  `json:"shape,omitempty"`
	TwinOf  *string `json:"twin_of,omitempty"`

	Operator         string `json:"operator,omitempty"`
	SeedMethod       string `json:"seed_method,omitempty"`
	InversePredicate string `json:"inverse_predicate,omitempty"`

	// Language is the row's language when the manifest holds more than one, or to restate the only one.
	Language string `json:"language,omitempty"`
	// Count is how many findings Coach reports for the row's (rule, path, subject): exactly this many. Absent means at least one.
	Count *int `json:"count,omitempty"`
	// Confidence is the confidence the reported finding carries.
	Confidence string `json:"confidence,omitempty"`
	// Recommendation asserts on the advice of the reported finding.
	Recommendation *RecommendationAssertion `json:"recommendation,omitempty"`
	// Basis names the published definition the assertions are derived from.
	Basis string `json:"basis,omitempty"`
}

// Manifest is the part of a fixture's manifest.json that holds the rows.
type Manifest struct {
	SchemaVersion string   `json:"schema_version"`
	Language      []string `json:"language"`
	Rows          []Row    `json:"rows"`
}

// Problem is one reason a manifest is not valid: the row it is about, the field, and what is wrong.
type Problem struct {
	Row     string
	Field   string
	Message string
}

// ValidationError is every problem found in a manifest.
type ValidationError struct {
	Problems []Problem
}

func (e *ValidationError) Error() string { return "" }
