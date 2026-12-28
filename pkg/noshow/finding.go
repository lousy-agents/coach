package noshow

// Finding is one thing to fix, in one place. A custom rule's findings follow the contract on Rule.Check, which says
// which fields the rule sets and which the library fills.
type Finding struct {
	// RuleID is "noshow/<name>" for a built-in rule or the custom rule's own namespaced id.
	RuleID string `json:"rule_id"`
	// RuleVersion is bumped when the rule's condition changes. It is 1 or more.
	RuleVersion int `json:"rule_version"`
	// ID is stable for this occurrence: the rule id, the path, and the Range's start line and column, joined by ":".
	// The line and column are 0 and 0 when there is no Range, and the column is 0 for a Range with no columns, so
	// every id has four parts. No rule id, built-in or custom, holds ":", so an id splits into its parts at its first
	// ":" and its last two, and a path that holds ":" cannot make two ids collide: a whole-file finding at "x:1:2"
	// gets "acme/check:x:1:2:0:0", a finding at "x" on line 1, column 2 "acme/check:x:1:2". It is a location key, not
	// a unique one: two findings share it when one rule makes both at the same path and position, as a custom rule may,
	// and as two patterns do in a text that is not written as it reads. Fingerprint tells them apart.
	ID string `json:"id"`
	// Fingerprint ignores line, severity and wording, so it survives edits that move or reword the finding. It counts
	// the findings before it in the file that share its rule, path, subject and evidence, so it is unique in a report;
	// for a custom rule they are counted by location, then in the order its Check returned them (see Rule.Check). It
	// leaves RuleVersion out on purpose, so a wording-only change keeps baselines: a rule whose condition changes and
	// should reset baselines changes its id.
	Fingerprint string   `json:"fingerprint"`
	Severity    Severity `json:"severity"`
	// Blocking is true when a caller that fails on findings should fail on this one. It is published as data.
	Blocking   bool       `json:"blocking"`
	Confidence Confidence `json:"confidence"`
	Basis      Basis      `json:"basis"`
	// Path is the repo-relative file the problem is in, or "." for a problem with the whole tree.
	Path string `json:"path"`
	// Range is nil for a finding about a whole file.
	Range *Range `json:"range,omitempty"`
	// Subject is the thing at fault, such as an import or link target.
	Subject RepositoryText `json:"subject"`
	// Evidence is the matched text.
	Evidence RepositoryText `json:"evidence"`
	// Problem says what is wrong with this occurrence. A custom rule's Problem is the rule's own text, cut to 4,096
	// bytes and then ending in "…" when it was longer.
	Problem string `json:"problem"`
	// Remediation says what to do about this occurrence, or that the fix cannot be determined. A custom rule's is cut
	// as its Problem is.
	Remediation string `json:"remediation"`
	// RelatedLocations lists every other location when a finding aggregates several. For a Claude import rule, or one
	// about frontmatter, they are the other paths at which the agent loads the same file, and for noshow/broken-reference
	// the other instruction paths that lead to it: one thing to fix, in path order, at most Limits.MaxRelatedLocations of them.
	// Before them stand the imports that load the files an import names in vain, when something else loads them all.
	RelatedLocations []Location `json:"related_locations,omitempty"`
	// RelatedLocationsLeftOut counts the other places past Limits.MaxRelatedLocations, which RelatedLocations leaves
	// out; 0 when it lists them all. The run stays complete.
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
// offsets within their lines, with EndColumn just past the span's last byte; a range with no columns covers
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

// relate adds one more place that the finding is about, up to limit of them.
func (f *Finding) relate(at Location, limit int) {
	if len(f.RelatedLocations) == limit {
		f.RelatedLocationsLeftOut++
		return
	}
	f.RelatedLocations = append(f.RelatedLocations, at)
}
