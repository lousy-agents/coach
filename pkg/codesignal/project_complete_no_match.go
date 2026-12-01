package codesignal

import "slices"

// isCompleteNoMatch reports whether the complete_no_match predicate holds:
// required coverage is complete, no active layer findings, no project change
// with an unknown lifecycle, and (in diff mode)
// zero introduced/resolved/existing project changes in the pre-filter summary.
//
// projectSummary carries lifecycle counts before IncludeResolved filtering, so
// a resolved change that was removed from the active set still blocks the
// predicate. projectChanges is the active (post-filter) set used to check for
// active layer-rule findings.
func isCompleteNoMatch(opts Options, prov *ProjectProvenance, input Input, projectSummary *ProjectSummary, projectChanges []ProjectChange) bool {
	if prov == nil || hasWorktreeScanIncomplete(input.Scope, input.Diagnostics) {
		return false
	}
	var baseModel, baseBypass string
	if prov.Base != nil {
		baseModel = prov.Base.Coverage.Model
		baseBypass = prov.Base.Coverage.Bypass
	}
	if !bothSidesRequiredComplete(
		prov.Head.Coverage.Model, prov.Head.Coverage.Bypass,
		baseModel, baseBypass,
		input.ProjectBaseAnalyzed,
	) {
		return false
	}
	if hasActiveLayerFinding(projectChanges) || hasUnknownProjectChange(projectChanges) {
		return false
	}
	return opts.Baseline || !hasPreFilterProjectChanges(projectSummary)
}

// bothSidesRequiredComplete reports whether required coverage is complete on every analyzed side. A clean verdict is
// qualified by an incomplete base too: lifecycle is unknown then, and an unknown lifecycle is not an all-clear, though it
// does not decide the exit status.
func bothSidesRequiredComplete(headModel, headBypass, baseModel, baseBypass string, projectBaseAnalyzed bool) bool {
	return requiredSideComplete(headModel, headBypass) &&
		(!projectBaseAnalyzed || requiredSideComplete(baseModel, baseBypass))
}

func hasActiveLayerFinding(projectChanges []ProjectChange) bool {
	return slices.ContainsFunc(projectChanges, func(ch ProjectChange) bool {
		return ch.RuleID == ruleLayerViolationID || ch.RuleID == ruleLayerBypassID
	})
}

// hasUnknownProjectChange matters even with complete coverage: an
// undetermined rename/copy leaves a change "unknown" whatever the coverage,
// and a finding whose lifecycle is unknown is not an absence of findings.
func hasUnknownProjectChange(projectChanges []ProjectChange) bool {
	return slices.ContainsFunc(projectChanges, func(ch ProjectChange) bool {
		return ch.Lifecycle == "unknown"
	})
}

func hasPreFilterProjectChanges(summary *ProjectSummary) bool {
	return summary != nil && (summary.IntroducedChanges > 0 || summary.ExistingChanges > 0 || summary.ResolvedChanges > 0)
}

// buildNextActions constructs the project_next_actions list when
// complete_no_match holds. Returns nil when completeNoMatch is false (the key
// is omitted from the report via omitempty).
func buildNextActions(opts Options, completeNoMatch bool, diagnostics []Diagnostic) []ProjectNextAction {
	if !completeNoMatch {
		return nil
	}
	var actions []ProjectNextAction
	if opts.Baseline {
		actions = append(actions, ProjectNextAction{Kind: "record_baseline"})
	}
	actions = append(actions, ProjectNextAction{Kind: "review_policy_coverage"})
	if len(diagnostics) > 0 {
		actions = append(actions, ProjectNextAction{Kind: "inspect_diagnostics"})
	}
	return actions
}
