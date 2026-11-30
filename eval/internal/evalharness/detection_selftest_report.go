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

// verdict names, on the error output, each mutation that did not turn its rule red, and is the exit status of the run:
// a run with no mutation in it is not a pass, because zero kills of zero mutations says nothing about the detector.
func (r selftestReport) verdict(stderr io.Writer) int {
	for _, result := range r.Mutations {
		if result.Outcome != mutationKilled {
			fmt.Fprintf(stderr, "not killed: %s: %s: %s\n", result.Name, result.Outcome, result.Detail)
		}
	}
	switch {
	case len(r.Mutations) == 0:
		fmt.Fprintln(stderr, "coach-eval detection-selftest: no covered rule has a mutation: the pack and the fixtures cover no rule the override can change, so H3 was not shown able to go red")
		return SelftestNothingToMutate
	case r.Summary.NotKilled > 0:
		return SelftestNotKilled
	}
	return SelftestOK
}

func (r selftestReport) print(stdout io.Writer) {
	encoded, _ := json.MarshalIndent(r, "", "  ")
	fmt.Fprintf(stdout, "%s\n", encoded)
}
