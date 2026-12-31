package policyproposal

import (
	"encoding/json"
	"fmt"
)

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
