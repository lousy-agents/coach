package doctor

// Report is the result of a run.
type Report struct {
	// SpecVersion is the semantic version of the spec data and rule set the run used.
	SpecVersion string `json:"spec_version"`
	Tool        Tool   `json:"tool"`
	// Complete is false when any notice marks the run incomplete.
	Complete         bool              `json:"complete"`
	IncompleteCauses []IncompleteCause `json:"incomplete_causes"`
	Scope            Scope             `json:"scope"`
	// Findings are the things to fix, in the report's order: blocking first, then by severity from critical to info and
	// confidence from high to low, then by path, range (a finding with none first, then by start line, start column, end line
	// and end column), rule id and id, comparing strings as UTF-8 bytes. Findings that tie on every key keep the order they were found in, a custom rule's the order
	// its Check returned them.
	Findings []Finding `json:"findings"`
	// Notices are the paths the run could not read, chose not to read, or cut off, in the order it met them.
	Notices []Notice `json:"notices"`
	Facts   Facts    `json:"facts"`
	Inputs  Inputs   `json:"inputs"`
}

// Tool names the library that wrote a report.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// IncompleteCause counts the notices of one code that marked a run incomplete.
type IncompleteCause struct {
	Code  NoticeCode `json:"code"`
	Count int        `json:"count"`
}

// ScopeMode is "full" for a run over the whole tree and "paths" for a run restricted to Input.Paths.
type ScopeMode string

// ScopeFull marks a run over the whole tree.
const ScopeFull ScopeMode = "full"

// Scope states what a run covered.
type Scope struct {
	Mode ScopeMode `json:"mode"`
	// Paths are the repo-relative paths a scoped run covered; empty in a full run.
	Paths []string `json:"paths"`
	// RulesSkipped are the ids of rules that did not run in this scope.
	RulesSkipped []string `json:"rules_skipped"`
}

// Inputs states what a run applied, so a reader can tell two reports' conditions apart.
type Inputs struct {
	// IgnoreSources names the ignore inputs applied.
	IgnoreSources []string `json:"ignore_sources"`
	// Limits are the limits applied, defaults filled in.
	Limits Limits `json:"limits"`
	// LinkFacts is true when the FS could report symbolic links (it implements fs.ReadLinkFS).
	LinkFacts bool `json:"link_facts"`
	// Overlay is true when the FS showed pending edits over the repository.
	Overlay bool `json:"overlay"`
	// HarnessAssumptions says what the run takes for granted about the coding agents. It is the same for every run of one
	// spec version, in the order of its ids.
	HarnessAssumptions []HarnessAssumption `json:"harness_assumptions"`
}

// HarnessAssumption is one thing the library takes for granted about a coding agent.
type HarnessAssumption struct {
	// ID names the assumption. A harness-behavior-unverified notice gives it in its detail's assumption.
	ID string `json:"id"`
	// Harness is the coding agent, by the name the rules use.
	Harness string `json:"harness"`
	// Text says what is assumed.
	Text string `json:"text"`
	// Version is the version of the coding agent it was checked against, Checked the day, as YYYY-MM-DD, and Source the
	// page that says how.
	Version string `json:"version"`
	Checked string `json:"checked"`
	Source  string `json:"source"`
}
