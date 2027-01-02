package evalmanifest

// ProblemGroup says whether a planted problem matches a shape that docs/cli-codesignal.md publishes for a rule.
type ProblemGroup string

const (
	InsideRules  ProblemGroup = "inside"
	OutsideRules ProblemGroup = "outside"
)

// ProofKind names what proves that a planted problem is present, or gone. None of them is Coach.
type ProofKind string

const (
	ProofLayerCheck  ProofKind = "layer_check"
	ProofBypassCheck ProofKind = "bypass_check"
	ProofGocognit    ProofKind = "gocognit"
	ProofGoTest      ProofKind = "go_test"
)

// SiteKind says what a site is.
type SiteKind string

const (
	FunctionSite SiteKind = "function"
	ImportSite   SiteKind = "import"
	CallSite     SiteKind = "call"
)

// Site is one place where a finding counts as being about the problem. The lines are those of the planted tree, so a
// grader of an edited tree has to find the site again by its symbol.
type Site struct {
	Kind SiteKind `json:"kind"`
	Path string   `json:"path"`
	// Symbol is the function or Type.Method, the import path, or the call as written.
	Symbol    string `json:"symbol"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

// PlantedProblem is one real problem the harness put into a tree: generation writes it and grading reads it. It is
// part of the answer key, so it never goes where an agent under test can read it.
type PlantedProblem struct {
	ID       string       `json:"id"`
	Class    string       `json:"class"`
	Group    ProblemGroup `json:"group"`
	Language string       `json:"language"`
	Proof    ProofKind    `json:"proof"`
	// ProofPath is the hidden test's file, and empty when a detector is the proof.
	ProofPath string `json:"proof_path,omitempty"`
	Sites     []Site `json:"sites"`
}
