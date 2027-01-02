package policyproposal

import (
	"fmt"
	"strings"
)

const noDirection = "no two parts of the code depend on each other in one direction only"

func proposeGo(repository Repository, request Request, counts SourceCounts, outcome Outcome) (Outcome, error) {
	sources, err := repository.GoSources()
	if err != nil {
		return Outcome{}, err
	}
	complete := len(sources.Unread) == 0
	noModule := complete && len(sources.Roots) == 0
	if noModule && counts.TypeScript > 0 && request.Language == "" {
		return Init(repository, Request{Language: languageTypeScript, Output: request.Output})
	}
	if err := refuseOutput(repository, request.Output, outcome); err != nil {
		return Outcome{}, err
	}
	if !complete {
		return unread(outcome, "Go", sources.Unread), nil
	}
	if noModule {
		return noRules(outcome, "no Go module was found, so there are no imports to read"), nil
	}
	proposal := Derive(sources.Files)
	outcome.Cycles, outcome.Unrelated = proposal.Cycles, proposal.Unrelated
	if len(proposal.Rules) == 0 {
		return noRules(outcome, noDirection), nil
	}
	return adoptable(repository, request.Output, outcome, proposal, proposal.Policy(sources.Roots))
}

func refuseOutput(repository Repository, output string, outcome Outcome) error {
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
	return refuseShadowing(repository, output, outcome)
}

// unread proposes nothing, because an import that was not read may break any rule the others support.
func unread(outcome Outcome, code string, gaps []string) Outcome {
	outcome = noRules(outcome, unreadReason(code)+"Fix and commit: "+strings.Join(gaps, ", "))
	outcome.NextAction = NextAction{Kind: ActionFixAndRerun, Words: outcome.InitWords}
	return outcome
}

func unreadReason(code string) string {
	return "part of the " + code + " code could not be read, and it could break any rule the rest supports. "
}

func noRules(outcome Outcome, reason string) Outcome {
	outcome.Status = StatusNoRules
	outcome.Reason = reason
	outcome.NextAction = NextAction{Kind: ActionScan, Words: []string{"coach", "codesignal", "--baseline"}}
	return outcome
}
