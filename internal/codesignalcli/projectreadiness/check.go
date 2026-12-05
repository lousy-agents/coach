package projectreadiness

type State string

const (
	Pass       State = "pass"
	Fail       State = "fail"
	NotChecked State = "not_checked"
)

// WarnCompilerDeclarationMismatch is the limit-class warning when a
// selected root's manifest declares a typescript version other than the
// compiler the scan will use. A winning non-project origin warns for any
// differing declaration (range or exact); a winning project origin warns
// only for a stale exact pin -- a range is never warned about, and range
// satisfaction is never evaluated. It never appears in gaps[] and carries
// no next action: Coach never edits manifests.
const WarnCompilerDeclarationMismatch = "compiler_declaration_mismatch"

// WarnProjectCompilerNotRun is the limit-class warning when a selected root's own compiler was refused and the scan used a compiler
// of another origin. Root is the repository path of the link that was refused and Cause says why.
const WarnProjectCompilerNotRun = "project_compiler_not_run"

type RootFinding struct {
	Root    string `json:"root"`
	Version string `json:"version,omitempty"`
}

type OriginFinding struct {
	Origin string
	Class  string
}

type DeclarationMismatch struct {
	Root     string
	Declared string
}

// Check is one entry in Checks. Which optional fields
// accompany which code is the frozen compiler-check contract, pinned by
// cmd/coach's aggregation acceptance table; the json:"-" fields never
// serialize and reach the customer as rendered text only. Kind and Origin
// are additive and omitempty, populated only on Runtime and PackageManager
// (PackageManager's Kind names the detected manager: npm, pnpm, bun, or
// yarn). PinnedVersion is PackageManager's alone: it records package.json's
// packageManager pin, which is reported but never classified against, since
// the frozen adapter rows run whichever binary PATH resolves (see
// checkPackageManager).
type Check struct {
	State             State         `json:"state"`
	Code              string        `json:"code,omitempty"`
	Kind              string        `json:"kind,omitempty"`
	Version           string        `json:"version,omitempty"`
	ExpectedVersion   string        `json:"expected_version,omitempty"`
	FoundVersion      string        `json:"found_version,omitempty"`
	PinnedVersion     string        `json:"pinned_version,omitempty"`
	SupportedVersions []string      `json:"supported_versions,omitempty"`
	RootFindings      []RootFinding `json:"root_findings,omitempty"`
	Origin            string        `json:"origin,omitempty"`
	Detail            string        `json:"detail,omitempty"`
	// Remedy is the way out of a policy gap this check found. It is the zero
	// value, RemedyNone, for every check that is not a policy gap.
	Remedy PolicyRemedy `json:"-"`
	// CauseText is, for a policy gap no remedy fixes, the reason in the words the
	// scan prints for the same policy, so a caller that cannot print the scan's own
	// error can still say why. It is empty for every other check. PolicyCause is the
	// same reason as a stable word.
	CauseText string `json:"-"`
	// PolicyCause is the same reason as a stable word, for the gap that this check
	// becomes. It is empty whenever a remedy names what to do.
	PolicyCause PolicyCause `json:"-"`

	DeclaredVersion   string          `json:"-"`
	DeclarationOrigin string          `json:"-"`
	OriginFindings    []OriginFinding `json:"-"`

	DeclarationMismatches []DeclarationMismatch `json:"-"`

	// RefusedProject is each project compiler that was refused, on a check that passes with a compiler of another origin.
	RefusedProject []Refusal `json:"-"`

	// MiseProvided is, for the runtime check, whether the Node on PATH is one mise installed: run through `mise exec`
	// without activation, its npm is not on PATH for a bare install command.
	MiseProvided bool `json:"-"`
}

// Refusal is a project compiler that was refused: the repository path of the link and why.
type Refusal struct {
	Path  string
	Cause string
}

// The causes of a refusal.
const (
	// RefusalCauseLeavesRepository is a link that leads outside the repository.
	RefusalCauseLeavesRepository = "leaves_repository"
	// RefusalCauseTooManyFiles is a compiler that holds more files than Coach checks.
	RefusalCauseTooManyFiles = "too_many_files"
	// RefusalCauseUnreadable is a part of the compiler that cannot be read.
	RefusalCauseUnreadable = "unreadable"
	// RefusalCauseExportsOutsidePackage is a package.json that names a file outside its package.
	RefusalCauseExportsOutsidePackage = "exports_outside_package"
	// RefusalCauseNotPublishedPackage is a compiler that is not the package npm publishes for its version.
	RefusalCauseNotPublishedPackage = "not_published_package"
)

var refusalEndings = map[string]string{
	RefusalCauseLeavesRepository:      " leads outside the repository, so Coach did not run it",
	RefusalCauseTooManyFiles:          " holds more files than Coach checks, so Coach did not run it",
	RefusalCauseUnreadable:            " could not be read, so Coach did not run it",
	RefusalCauseExportsOutsidePackage: " names a file outside its package, so Coach did not run it",
	RefusalCauseNotPublishedPackage:   " does not match the published package, so Coach did not run it",
}

// RefusalSentence is a refusal in words, for a path that the caller has made safe to show.
func RefusalSentence(path, cause string) string {
	if ending, ok := refusalEndings[cause]; ok {
		return path + ending
	}
	return path + " was refused, so Coach did not run it"
}

type Checks struct {
	ProjectShape   Check `json:"project_shape"`
	Policy         Check `json:"policy"`
	Node           Check `json:"node"`
	Runtime        Check `json:"runtime"`
	Compiler       Check `json:"compiler"`
	PackageManager Check `json:"package_manager"`
}

// WithCause is c with the reason a policy gap has no way out, as the sentence the scan prints and as
// the stable word. A check that names a remedy keeps neither, because the remedy is the answer: it is
// the one gate for both, so a gap never carries a cause beside an action.
func (c Check) WithCause(text string, word PolicyCause) Check {
	if _, named := NextActionForRemedy(c.Remedy); named {
		return c
	}
	c.CauseText, c.PolicyCause = text, word
	return c
}
