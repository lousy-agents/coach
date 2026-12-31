package policyproposal

import (
	"encoding/json"
	"fmt"
	"slices"
)

const (
	canonicalPolicyPath = ".lousy-agents/coach.json"
	legacyPolicyPath    = "project.json"

	languageGo         = "go"
	languageTypeScript = "typescript"
)

// Repository is what Init needs to know about, and may add to, the repository it onboards.
type Repository interface {
	// Revision is the commit the proposal is derived from.
	Revision() string
	// Policy is the policy file at a repository-relative path, on disk or at the revision. A file that fails the
	// policy schema is a UsageError, except at project.json, which other tools also use.
	Policy(path string) (ExistingPolicy, error)
	// GoSources is the Go project at the revision.
	GoSources() (Sources, error)
	// EntryExists is whether anything is at an --output path. A path that cannot name a new file is a UsageError.
	EntryExists(path string) (bool, error)
	// CheckPolicy says why a scan would refuse a policy with this content, nil where it would read it.
	CheckPolicy(content []byte) error
	// Create writes a new policy file and never replaces an entry: one already there is a UsageError.
	Create(path string, content []byte) error
}

// ExistingPolicy is what a policy path holds.
type ExistingPolicy struct {
	Found  bool
	OnDisk bool
	// Language is the analysis the policy belongs to; a policy that names none is a Go policy.
	Language string
}

// Sources is the Go project a proposal is derived from.
type Sources struct {
	Files []File
	// Roots are the Go module and workspace roots, empty where there is no Go module.
	Roots []string
	// HasTypeScript is whether the repository also holds TypeScript.
	HasTypeScript bool
}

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

// policyPathFor is where the policy of a language lives, and what is there. The canonical file and project.json hold
// one language each, so a policy for the other one goes beside them under a name of its own.
func policyPathFor(repository Repository, language string) (string, ExistingPolicy, error) {
	for _, path := range []string{canonicalPolicyPath, legacyPolicyPath} {
		existing, err := repository.Policy(path)
		if err != nil {
			return "", ExistingPolicy{}, err
		}
		if !existing.Found {
			continue
		}
		if existing.Language == language {
			return path, existing, nil
		}
		own := ".lousy-agents/coach." + language + ".json"
		existing, err = repository.Policy(own)
		return own, existing, err
	}
	return canonicalPolicyPath, ExistingPolicy{}, nil
}

func alreadyConfigured(outcome Outcome, existing ExistingPolicy) Outcome {
	outcome.Status = StatusAlreadyConfigured
	if !existing.OnDisk {
		outcome.NextAction = NextAction{Kind: ActionRestorePolicy, Words: []string{"git", "restore", outcome.PolicyPath}}
		return outcome
	}
	words := []string{"coach", "codesignal", "--baseline"}
	if !slices.Contains([]string{canonicalPolicyPath, legacyPolicyPath}, outcome.PolicyPath) {
		words = append(words, "--project-config", outcome.PolicyPath)
	}
	outcome.NextAction = NextAction{Kind: ActionScan, Words: words}
	return outcome
}

func propose(repository Repository, output string, outcome Outcome) (Outcome, error) {
	sources, err := repository.GoSources()
	if err != nil {
		return Outcome{}, err
	}
	if len(sources.Roots) == 0 && sources.HasTypeScript {
		return Outcome{}, &UsageError{Message: noTypeScriptYet}
	}
	if err := refuseTakenOutput(repository, output); err != nil {
		return Outcome{}, err
	}
	if len(sources.Roots) == 0 {
		return noRules(outcome, "no Go module was found, so there are no imports to read"), nil
	}
	proposal := Derive(sources.Files)
	if len(proposal.Rules) == 0 {
		return noRules(outcome, "no two parts of the code depend on each other in one direction only"), nil
	}
	return adoptable(repository, output, outcome, proposal, proposal.Policy(sources.Roots))
}

func refuseTakenOutput(repository Repository, output string) error {
	if output == "" {
		return nil
	}
	exists, err := repository.EntryExists(output)
	if err != nil {
		return err
	}
	if exists {
		return &UsageError{Message: fmt.Sprintf("--output %s already exists, and --init never replaces a file", output)}
	}
	return nil
}

func noRules(outcome Outcome, reason string) Outcome {
	outcome.Status = StatusNoRules
	outcome.Reason = reason
	outcome.NextAction = NextAction{Kind: ActionScan, Words: []string{"coach", "codesignal", "--baseline"}}
	return outcome
}

func adoptable(repository Repository, output string, outcome Outcome, proposal Proposal, policy Policy) (Outcome, error) {
	content, err := json.MarshalIndent(policy, "", "  ")
	if err != nil {
		return Outcome{}, err
	}
	if err := repository.CheckPolicy(content); err != nil {
		return noRules(outcome, "a scan would refuse the policy these imports support: "+err.Error()), nil
	}
	outcome.Status = StatusProposed
	outcome.Policy, outcome.Rules = &policy, proposal.Rules
	outcome.NextAction = NextAction{Kind: ActionReviewAndAdopt, RequiresPerson: true}
	if output == "" {
		return outcome, nil
	}
	if err := repository.Create(output, append(content, '\n')); err != nil {
		return Outcome{}, err
	}
	outcome.Written = output
	outcome.NextAction = NextAction{Kind: ActionCommit, RequiresPerson: true}
	return outcome, nil
}
