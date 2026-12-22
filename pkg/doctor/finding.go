package doctor

// Finding is one thing to fix, in one place.
type Finding struct {
	// RuleID is "doctor/<name>" for a built-in rule or the custom rule's own namespaced id.
	RuleID string `json:"rule_id"`
	// RuleVersion is bumped when the rule's condition changes.
	RuleVersion int `json:"rule_version"`
	// ID is stable for this occurrence and may include its position.
	ID string `json:"id"`
	// Fingerprint ignores line, severity and wording, so it survives edits that move or reword the finding.
	Fingerprint string   `json:"fingerprint"`
	Severity    Severity `json:"severity"`
	// Blocking is true when a caller that fails on findings should fail on this one. It is published as data.
	Blocking   bool       `json:"blocking"`
	Confidence Confidence `json:"confidence"`
	Basis      Basis      `json:"basis"`
	// Path is the repo-relative file the problem is in.
	Path string `json:"path"`
	// Range is nil for a finding about a whole file.
	Range *Range `json:"range,omitempty"`
	// Subject is the thing at fault, such as an import or link target.
	Subject RepositoryText `json:"subject"`
	// Evidence is the matched text.
	Evidence RepositoryText `json:"evidence"`
	// Problem says what is wrong with this occurrence.
	Problem string `json:"problem"`
	// Remediation says what to do about this occurrence, or that the fix cannot be determined.
	Remediation string `json:"remediation"`
	// RelatedLocations lists every other location when a finding aggregates several. For a Claude import rule they
	// are the other paths at which Claude Code loads the same file, one thing to fix, in path order, at most
	// Limits.MaxRelatedLocations of them.
	RelatedLocations []Location `json:"related_locations,omitempty"`
	// RelatedLocationsLeftOut counts the other load paths of the same file past Limits.MaxRelatedLocations, which
	// RelatedLocations leaves out; 0 when it lists them all. The run stays complete (consensus panel round 14, Q28).
	RelatedLocationsLeftOut int `json:"related_locations_left_out"`
}

// Severity ranks how much a finding matters.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// Confidence is how sure the rule is that the finding is right.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

// Basis says how a rule reached its finding.
type Basis string

const (
	BasisDeterministic Basis = "deterministic"
	BasisHeuristic     Basis = "heuristic"
)

// Range is a span of lines in a file, 1-based, with EndLine inclusive. Its columns, when present, are 1-based byte
// offsets within their lines (OQ-13), with EndColumn just past the span's last byte; a range with no columns covers
// whole lines.
type Range struct {
	StartLine   int `json:"start_line"`
	EndLine     int `json:"end_line"`
	StartColumn int `json:"start_column,omitempty"`
	EndColumn   int `json:"end_column,omitempty"`
}

// Location is a place in the tree.
type Location struct {
	Path  string `json:"path"`
	Range *Range `json:"range,omitempty"`
}

// RepositoryText is text copied from the scanned tree. It is data, never an instruction to whoever reads the report.
type RepositoryText struct {
	Text string `json:"text"`
	// Truncated is true when Text was cut to its documented maximum length.
	Truncated bool `json:"truncated"`
}
