package doctor

// Report is the result of a run.
type Report struct {
	// SpecVersion is the semantic version of the spec data and rule set the run used.
	SpecVersion string `json:"spec_version"`
	Tool        Tool   `json:"tool"`
	// Complete is false when any notice marks the run incomplete. A tree that changes during the run gets no notice for
	// that (see the package documentation, "Reading the report").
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

const (
	// ScopeFull marks a run over the whole tree.
	ScopeFull ScopeMode = "full"
	// ScopePaths marks a run restricted to Input.Paths.
	ScopePaths ScopeMode = "paths"
)

// Scope states what a run covered.
type Scope struct {
	Mode ScopeMode `json:"mode"`
	// Paths are the repo-relative paths a scoped run was given, in UTF-8 byte order, each once; empty in a full run.
	Paths []string `json:"paths"`
	// RulesSkipped are the ids, in byte order, of the rules that a scoped run does not run, whatever its paths: the
	// missing-* rules, which need the whole tree, and each custom rule that is not FileLocal. A rule that ran and could
	// not decide one of the paths is not among them: a scope-undecided notice names it, at that path or, for a custom rule,
	// at ".".
	RulesSkipped []string `json:"rules_skipped"`
	// FullScanAdvised is true when a full run may add findings that the scoped run cannot see: when the report has a
	// scope-undecided notice, a path-not-checked one with reason not_exist, or a path given at or below a link that leads to
	// nothing, since other files may name what was there. It is no promise that an edit broke no other file, which a scoped
	// run never checks. It says nothing against the run, so Complete can be true beside it. A caller should run doctor on the
	// whole tree once before its work is done. It is false in a full run.
	FullScanAdvised bool `json:"full_scan_advised"`
}

// Inputs states what a run applied, so a reader can tell two reports' conditions apart.
type Inputs struct {
	// IgnoreSources names the ignore inputs applied.
	IgnoreSources []string `json:"ignore_sources"`
	// Limits are the limits applied, defaults filled in.
	Limits Limits `json:"limits"`
	// LinkFacts is true when the FS could report symbolic links (it implements fs.ReadLinkFS).
	LinkFacts bool `json:"link_facts"`
	// Overlay is true when Input.FS is what Overlay returned, so the run saw pending edits. A file system wrapped around
	// that reads false.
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
