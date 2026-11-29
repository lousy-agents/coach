package evalharness

import (
	"encoding/json"
	"fmt"
	"io"
)

// The outcome of one mutation.
const (
	mutationKilled      = "killed"
	mutationSurvived    = "survived"
	mutationCoachFailed = "coach_failed"
)

type mutationResult struct {
	Name    string `json:"name"`
	RuleID  string `json:"rule_id"`
	Outcome string `json:"outcome"`
	Detail  string `json:"detail,omitempty"`
}

type noMutationEntry struct {
	RuleID string `json:"rule_id"`
	Reason string `json:"reason"`
}

type selftestSummary struct {
	Killed    int `json:"killed"`
	NotKilled int `json:"not_killed"`
}

type selftestReport struct {
	Baseline   string            `json:"baseline"`
	Mutations  []mutationResult  `json:"mutations"`
	NoMutation []noMutationEntry `json:"no_mutation"`
	Summary    selftestSummary   `json:"summary"`
}

func (r *selftestReport) record(result mutationResult) {
	r.Mutations = append(r.Mutations, result)
	if result.Outcome == mutationKilled {
		r.Summary.Killed++
		return
	}
	r.Summary.NotKilled++
}

// printNotKilled names, on the error output, each mutation that did not turn its rule red.
func (r selftestReport) printNotKilled(stderr io.Writer) {
	for _, result := range r.Mutations {
		if result.Outcome != mutationKilled {
			fmt.Fprintf(stderr, "not killed: %s: %s: %s\n", result.Name, result.Outcome, result.Detail)
		}
	}
}

func (r selftestReport) print(stdout io.Writer) {
	encoded, _ := json.MarshalIndent(r, "", "  ")
	fmt.Fprintf(stdout, "%s\n", encoded)
}
