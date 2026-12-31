package policyproposal

import "slices"

const (
	canonicalPolicyPath = ".lousy-agents/coach.json"
	legacyPolicyPath    = "project.json"
)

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
