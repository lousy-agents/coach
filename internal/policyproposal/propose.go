package policyproposal

import (
	"fmt"
	"strings"
)

func propose(repository Repository, output string, outcome Outcome) (Outcome, error) {
	sources, err := repository.GoSources()
	if err != nil {
		return Outcome{}, err
	}
	complete := len(sources.Unread) == 0
	if complete && len(sources.Roots) == 0 && sources.HasTypeScript {
		return typeScript(repository, outcome.Revision)
	}
	if err := refuseOutput(repository, output, outcome.PolicyPath); err != nil {
		return Outcome{}, err
	}
	if !complete {
		return unread(outcome, sources.Unread), nil
	}
	if len(sources.Roots) == 0 {
		return noRules(outcome, "no Go module was found, so there are no imports to read"), nil
	}
	proposal := Derive(sources.Files)
	outcome.Cycles, outcome.Unrelated = proposal.Cycles, proposal.Unrelated
	if len(proposal.Rules) == 0 {
		return noRules(outcome, "no two parts of the code depend on each other in one direction only"), nil
	}
	return adoptable(repository, output, outcome, proposal, proposal.Policy(sources.Roots))
}

func refuseOutput(repository Repository, output, policyPath string) error {
	if output == "" {
		return nil
	}
	taken, err := repository.EntryExists(output)
	if err != nil {
		return err
	}
	if taken {
		return &UsageError{Message: fmt.Sprintf("--output %s already exists on disk or at HEAD, and --init never replaces a file", output)}
	}
	return refuseShadowing(repository, output, policyPath)
}

// unread proposes nothing, because an import that was not read may break any rule the others support.
func unread(outcome Outcome, gaps []string) Outcome {
	outcome = noRules(outcome, "part of the Go code could not be read, and it could break any rule the rest supports. "+
		"Fix and commit: "+strings.Join(gaps, ", "))
	outcome.NextAction = NextAction{Kind: ActionFixAndRerun, Words: []string{"coach", "codesignal", "--init"}}
	return outcome
}

func noRules(outcome Outcome, reason string) Outcome {
	outcome.Status = StatusNoRules
	outcome.Reason = reason
	outcome.NextAction = NextAction{Kind: ActionScan, Words: []string{"coach", "codesignal", "--baseline"}}
	return outcome
}
