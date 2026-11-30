package evalharness

import (
	"fmt"
	"io"
	"slices"
)

// Exit codes of `coach-eval detection-selftest` (design section 10).
const (
	SelftestOK             = 0
	SelftestNotKilled      = 1
	SelftestOverrideAbsent = 2
	// SelftestNothingToMutate is the same status as an absent override: a precondition of the proof failed, so nothing
	// was shown either way.
	SelftestNothingToMutate = 2
)

// DetectionSelftest proves that H3 can go red. It runs the detection on an unmodified coach, which must be green, and
// then once per mutation of a covered rule (a disabled rule, a lowered threshold) with the override of a coach built
// with -tags coach_eval_override. A mutation is killed when the detection exits 1 and the row of the rule it targets is
// the red one; a red row of another rule, a green run and a coach that exits non-zero are not kills. It exits 1 when a
// mutation is not killed or the baseline is not green, and 2 when the coach has no override, the input is unusable or no
// covered rule had a mutation to run, since a run that killed nothing and ran nothing proves nothing; it has no way to
// skip (design sections 8 and 10).
func DetectionSelftest(args []string, stdout, stderr io.Writer) int {
	options, err := parseDetectionOptions(args, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval detection-selftest: %v\n", err)
		return SelftestOverrideAbsent
	}
	if err := probeOverride(options.coach); err != nil {
		fmt.Fprintf(stderr, "coach-eval detection-selftest: %v\n", err)
		return SelftestOverrideAbsent
	}
	jsonArgs := append(slices.Clone(args), "--format", "json")
	code, baseline, detail := detectUnder("", jsonArgs)
	if code != DetectionOK {
		return baselineRefusal(code, detail, stderr)
	}
	report := selftestReport{Baseline: "green", Mutations: []mutationResult{}, NoMutation: []noMutationEntry{}}
	for _, rule := range baseline.Rules {
		report.mutate(rule, jsonArgs)
	}
	report.print(stdout)
	return report.verdict(stderr)
}

// mutate runs the mutations of one rule, or lists it with the reason it has none.
func (r *selftestReport) mutate(rule detectionRuleReport, args []string) {
	if reason := noMutationReason(rule); reason != "" {
		r.NoMutation = append(r.NoMutation, noMutationEntry{RuleID: rule.RuleID, Reason: reason})
		return
	}
	for _, mutation := range mutationsOf(rule.RuleID) {
		r.record(runMutation(mutation, args))
	}
}

func noMutationReason(rule detectionRuleReport) string {
	switch {
	case rule.Status != ruleCovered:
		return "not covered"
	case slices.Contains(outsideOverrideSurface, rule.RuleID):
		return "not in the override surface"
	}
	return ""
}

// runMutation runs the detection under the mutation's override and judges whether the targeted rule's row went red.
func runMutation(mutation selftestMutation, args []string) mutationResult {
	code, table, detail := detectUnder(mutation.override, args)
	result := mutationResult{Name: mutation.name, RuleID: mutation.ruleID}
	switch {
	case code == DetectionOK:
		result.Outcome, result.Detail = mutationSurvived, "the detection stayed green"
	case code != DetectionMismatch:
		result.Outcome, result.Detail = mutationCoachFailed, fmt.Sprintf("detection exited %d: %s", code, detail)
	case ruleResult(table, mutation.ruleID) != detectionFail:
		result.Outcome, result.Detail = mutationSurvived, "the detection went red, but not on this rule"
	default:
		result.Outcome = mutationKilled
	}
	return result
}

func ruleResult(table detectionTable, ruleID string) string {
	for _, rule := range table.Rules {
		if rule.RuleID == ruleID {
			return rule.Result
		}
	}
	return ""
}

// baselineRefusal ends a run whose baseline detection did not exit 0. An input that detection refuses as unusable (no
// fixture and no pack, a missing compiler) leaves nothing to mutate, which is a failed precondition like an absent
// override; any other status is a baseline that is red or that coach could not scan, and proves nothing.
func baselineRefusal(code int, detail string, stderr io.Writer) int {
	if code == DetectionUnusable {
		fmt.Fprintf(stderr, "coach-eval detection-selftest: no mutation could run: the baseline detection refused its input (exit %d): %s\n", code, detail)
		return SelftestNothingToMutate
	}
	fmt.Fprintf(stderr, "coach-eval detection-selftest: the baseline is not green: detection exited %d: %s\n", code, detail)
	return SelftestNotKilled
}
