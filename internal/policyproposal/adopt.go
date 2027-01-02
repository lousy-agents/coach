package policyproposal

import "encoding/json"

func adoptable(repository Repository, output string, outcome Outcome, proposal Proposal, policy Policy) (Outcome, error) {
	content, err := json.MarshalIndent(policy, "", "  ")
	if err != nil {
		return Outcome{}, err
	}
	if err := repository.CheckPolicy(content); err != nil {
		return noRules(outcome, "a scan would refuse the policy these imports support: "+err.Error()), nil
	}
	verification, err := repository.Verify(outcome.Language, outcome.PolicyPath, content)
	if err != nil {
		return Outcome{}, err
	}
	outcome.Verification = &verification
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
