package policyproposal

import (
	"fmt"
	"slices"
	"strings"
)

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
	outcome.NextAction = NextAction{Kind: ActionScan, Words: ScanWords(outcome.PolicyPath)}
	return outcome
}

// LoadedByDefaultScan is whether a scan reads the policy at a path without being told to.
func LoadedByDefaultScan(policyPath string) bool {
	return slices.Contains([]string{canonicalPolicyPath, legacyPolicyPath}, policyPath)
}

// ScanWords is the command that scans with the policy at a path.
func ScanWords(policyPath string) []string {
	words := []string{"coach", "codesignal", "--baseline"}
	if !LoadedByDefaultScan(policyPath) {
		words = append(words, "--project-config", policyPath)
	}
	return words
}

// refuseShadowing refuses an output that a scan would load by itself while a policy is already there for another
// language: the new file would take its place, or never be read.
func refuseShadowing(repository Repository, output string, outcome Outcome) error {
	if !LoadedByDefaultScan(output) || output == outcome.PolicyPath {
		return nil
	}
	for _, found := range []string{canonicalPolicyPath, legacyPolicyPath} {
		existing, err := repository.Policy(found)
		if err != nil {
			return err
		}
		if existing.Found && existing.Language != outcome.Language {
			return &UsageError{Message: fmt.Sprintf(
				"--output %s: a Coach policy is already at %s, so nothing was written. Run %s --output %s",
				output, found, strings.Join(outcome.InitWords, " "), outcome.PolicyPath)}
		}
	}
	return nil
}
