package evalfreshclone

import "context"

// Language selects which coach checks a repository is run through.
type Language string

const (
	Go         Language = "go"
	TypeScript Language = "typescript"
)

// Repo is one external repository pinned to a commit.
type Repo struct {
	Name     string
	URL      string
	SHA      string
	Language Language
}

// Check is one coach invocation against a clone.
type Check string

const (
	Baseline     Check = "baseline"
	CheckProject Check = "check-project"
	CheckClone   Check = "clone"
)

// Outcome is how a run ended.
type Outcome string

const (
	OutcomeReport     Outcome = "report"
	OutcomeNextAction Outcome = "one-clear-next-action"
	OutcomeFailure    Outcome = "failure"
	OutcomeRefusal    Outcome = "refusal"
)

// Result is what a Runner captured from one coach invocation.
type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
	StartErr error
}

// Verdict is Classify's judgement of one Result.
type Verdict struct {
	Outcome Outcome
	Reason  string
}

// Cloner materialises repo at repo.SHA into the empty directory dir.
type Cloner interface {
	Clone(ctx context.Context, repo Repo, dir string) error
}

// Runner runs coach with args inside dir from a clean environment.
type Runner interface {
	Run(ctx context.Context, dir string, args []string) Result
}

// Run is one classified invocation.
type Run struct {
	Repo     string
	Check    Check
	Verdict  Verdict
	Captured string
}

// Report is every run of one measurement.
type Report struct {
	Runs []Run
}
