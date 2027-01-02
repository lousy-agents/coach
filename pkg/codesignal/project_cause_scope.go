package codesignal

import (
	"sort"

	"github.com/lousy-agents/coach/pkg/domain"
)

// ProjectCauseKind says which project rules' findings a coverage cause could change. The rule is the cause's effect,
// not the phase that reports it: a cause is a search cause only when no layer-violation finding could appear, vanish or
// change because of it.
type ProjectCauseKind string

const (
	// ProjectCauseSearch could change only architecture.layer_bypass findings: the import graph was read in full.
	ProjectCauseSearch ProjectCauseKind = "search"
	// ProjectCauseModel could change the findings of every project rule.
	ProjectCauseModel ProjectCauseKind = "model"
)

type projectCause struct {
	kind ProjectCauseKind
	// stopsPartWay marks a budget or a walk that stopped, so the rules it feeds ran on what had been read.
	stopsPartWay bool
}

// projectCauses classifies every coverage cause Coach reports, and docs/cli-codesignal.md lists the same table. A code
// that is missing is a model cause, the scope that claims nothing it cannot back; a test fails until each code the
// backends declare is listed here (#1211).
var projectCauses = map[string]projectCause{
	"project_callgraph_budget_exceeded":                  {ProjectCauseSearch, true},
	"project_callgraph_build_failed":                     {ProjectCauseSearch, false},
	"project_call_unresolved_interface":                  {ProjectCauseSearch, false},
	"project_call_unresolved_function_value":             {ProjectCauseSearch, false},
	"project_call_unresolved_reflection":                 {ProjectCauseSearch, false},
	"project_call_unresolved_framework_registration":     {ProjectCauseSearch, false},
	"project_call_unresolved_synthetic_wrapper":          {ProjectCauseSearch, false},
	domain.DiagLayerBypassBudgetExceeded:                 {ProjectCauseSearch, true},
	domain.DiagLayerBypassFunctionValueNotFollowed:       {ProjectCauseSearch, false},
	domain.DiagLayerBypassFunctionValuePassedNotFollowed: {ProjectCauseSearch, false},
	domain.DiagLayerBypassNoSources:                      {ProjectCauseSearch, false},
	domain.DiagLayerBypassSourceLoadFailed:               {ProjectCauseSearch, false},
	domain.DiagReachabilityBudgetExceeded:                {ProjectCauseSearch, true},
	domain.DiagReachabilitySourceLoadFailed:              {ProjectCauseSearch, false},
	domain.TSGapUnresolvedHandler:                        {ProjectCauseSearch, true},
	domain.TSGapStandardLibrary:                          {ProjectCauseSearch, true},
	domain.TSGapDynamicImport:                            {ProjectCauseSearch, true},
	"ts_reachability_local_call_not_followed_gap":        {ProjectCauseSearch, false},
	"ts_reachability_framework_types_unavailable":        {ProjectCauseSearch, false},
	domain.DiagTSNoRouteSources:                          {ProjectCauseSearch, false},
	"ts_reachability_unmatched_sink_call_gap":            {ProjectCauseSearch, false},
	"ts_reachability_unread_route_path_gap":              {ProjectCauseSearch, false},
	"ts_reachability_untraced_route_receiver_gap":        {ProjectCauseSearch, false},
	domain.TSGapSpecifierHopCap:                          {ProjectCauseSearch, false},
	"ts_reachability_type_only_gap":                      {ProjectCauseSearch, false},
	"ts_reachability_unresolved_type_gap":                {ProjectCauseSearch, false},
	domain.TSGapUnestablishedImport:                      {ProjectCauseSearch, false},
	domain.DiagLayerBypassAmbiguousLayer:                 {ProjectCauseModel, false},
	domain.DiagLayerBypassRequiredLayerUnmatched:         {ProjectCauseModel, false},
	domain.DiagBackendUnavailable:                        {ProjectCauseModel, false},
	domain.DiagRootScopeIncomplete:                       {ProjectCauseModel, true},
	domain.DiagRootSourcesUnlisted:                       {ProjectCauseModel, false},
	domain.DiagLayerSourcesUnlisted:                      {ProjectCauseModel, false},
	domain.DiagSourcesListedNotAnalysed:                  {ProjectCauseModel, false},
	domain.DiagTestSourcesUnlisted:                       {ProjectCauseModel, false},
	domain.DiagTestSourcesListedNotAnalysed:              {ProjectCauseModel, false},
	"project_file_budget_exceeded":                       {ProjectCauseModel, true},
	"project_file_syntax_error":                          {ProjectCauseModel, false},
	"project_file_unavailable":                           {ProjectCauseModel, false},
	"project_root_unavailable":                           {ProjectCauseModel, false},
	"project_root_outside_snapshot":                      {ProjectCauseModel, false},
	"project_root_invalid":                               {ProjectCauseModel, false},
	"project_root_duplicate":                             {ProjectCauseModel, false},
	"project_root_ambiguous":                             {ProjectCauseModel, false},
	"project_root_incomplete":                            {ProjectCauseModel, true},
	"project_roots_empty":                                {ProjectCauseModel, false},
	"ts_project_root_unavailable":                        {ProjectCauseModel, false},
	"ts_project_root_incomplete":                         {ProjectCauseModel, true},
	"ts_no_project_config":                               {ProjectCauseModel, false},
	"ts_config_diagnostic":                               {ProjectCauseModel, false},
	domain.DiagTSConfigSymlinkNotFollowed:                {ProjectCauseModel, false},
	"ts_base_url_unresolved_import":                      {ProjectCauseModel, false},
	"ts_extends_cycle":                                   {ProjectCauseModel, false},
	"ts_reference_cycle":                                 {ProjectCauseModel, false},
	"ts_reference_outside_repository":                    {ProjectCauseModel, false},
	"ts_reference_outside_roots":                         {ProjectCauseModel, false},
	"ts_reference_unresolved":                            {ProjectCauseModel, false},
	"ts_sidecar_timeout":                                 {ProjectCauseModel, false},
	"ts_source_file_missing":                             {ProjectCauseModel, false},
}

// ProjectCauseKindOf is the kind of the cause with code, and whether the table lists it.
func ProjectCauseKindOf(code string) (ProjectCauseKind, bool) {
	cause, ok := projectCauses[code]
	if !ok {
		return ProjectCauseModel, false
	}
	return cause.kind, true
}

// ProjectCauseRules are the project rules whose findings the cause with code could change.
func ProjectCauseRules(code string) []string {
	if kind, _ := ProjectCauseKindOf(code); kind == ProjectCauseSearch {
		return []string{LayerBypassRuleID}
	}
	return []string{LayerBypassRuleID, LayerViolationRuleID}
}

// ProjectCauseStopsPartWay reports whether the cause with code is a budget or a walk that stopped, so the rules it
// feeds ran on what had been read rather than not at all.
func ProjectCauseStopsPartWay(code string) bool {
	return projectCauses[code].stopsPartWay
}

// ProjectCauseCodes are the codes the table lists, sorted.
func ProjectCauseCodes() []string {
	codes := make([]string, 0, len(projectCauses))
	for code := range projectCauses {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

// OnlySearchCauses reports whether diagnostics hold at least one cause and every one of them is a search cause. An
// incomplete coverage with no cause at all is not one: nothing then says which rules it could affect.
func OnlySearchCauses(diagnostics []domain.Diagnostic) bool {
	if len(diagnostics) == 0 {
		return false
	}
	for _, diagnostic := range diagnostics {
		if kind, _ := ProjectCauseKindOf(diagnostic.Code); kind != ProjectCauseSearch {
			return false
		}
	}
	return true
}
