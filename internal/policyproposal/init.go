package policyproposal

const (
	languageGo         = "go"
	languageTypeScript = "typescript"
)

// UsageError is a refusal the person running the command can act on.
type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

// Request is what the command was asked for.
type Request struct {
	Language string
	// Output is the file to create, "" to write nothing.
	Output string
}

// Statuses of an Outcome.
const (
	StatusProposed          = "proposed"
	StatusNoRules           = "no_rules"
	StatusAlreadyConfigured = "already_configured"
)

// Kinds of NextAction.
const (
	ActionReviewAndAdopt = "review_and_adopt"
	ActionCommit         = "commit"
	ActionScan           = "scan"
	ActionRestorePolicy  = "restore_policy"
)

// NextAction is the one thing to do after the command.
type NextAction struct {
	Kind           string
	RequiresPerson bool
	// Words is the command to run, nil where a person has to decide first.
	Words []string
}

// Outcome is what Init found.
type Outcome struct {
	Status     string
	Revision   string
	Language   string
	PolicyPath string
	// Written is the file Init created, "" if none.
	Written string
	// Policy is nil unless the status is proposed.
	Policy *Policy
	Rules  []Rule
	// Reason says why there is no rule.
	Reason     string
	NextAction NextAction
}

const noTypeScriptYet = "coach codesignal --init does not propose TypeScript policies yet. " +
	"Next: in a terminal, run coach codesignal --baseline --suggest-project-config --project-language typescript"

// Init proposes a Go policy for repository, and writes it only where request names an output path.
func Init(repository Repository, request Request) (Outcome, error) {
	if request.Language == languageTypeScript {
		return Outcome{}, &UsageError{Message: noTypeScriptYet}
	}
	outcome := Outcome{Revision: repository.Revision(), Language: languageGo}
	path, existing, err := policyPathFor(repository, languageGo)
	if err != nil {
		return Outcome{}, err
	}
	outcome.PolicyPath = path
	if existing.Found {
		return alreadyConfigured(outcome, existing), nil
	}
	return propose(repository, request.Output, outcome)
}
