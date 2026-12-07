package domain

import (
	"sort"
)

// InclusionRuleTSConfigIncludesNoTestClassification is the inclusion rule
// recorded on a TypeScript ProjectScope.
const InclusionRuleTSConfigIncludesNoTestClassification = "tsconfig_includes_no_test_classification"

// ProjectScopeRoot is one policy root's candidate and analyzed file counts.
type ProjectScopeRoot struct {
	Root           string `json:"root"`
	CandidateFiles int    `json:"candidate_files"`
	AnalyzedFiles  int    `json:"analyzed_files"`
}

// ProjectScope is the per-revision scope classification: which policy roots
// were analyzed and which configured layers matched those files.
type ProjectScope struct {
	InclusionRule   string             `json:"inclusion_rule"`
	PatternSet      string             `json:"pattern_set"`
	Roots           []ProjectScopeRoot `json:"roots"`
	MatchedLayers   []string           `json:"matched_layers"`
	UnmatchedLayers []string           `json:"unmatched_layers"`

	// LayerMembership is nil when it could not be computed: the policy
	// declares no layers, a policy root analyzed no file, or the analyzer
	// reported file counts without the matching path lists. Nil means "not
	// computed", never zero.
	LayerMembership *LayerMembership `json:"layer_membership,omitempty"`
}

// RootScope is the candidate and analyzed file set for one policy root.
type RootScope struct {
	Root            string   `json:"root"`
	CandidateFiles  int      `json:"candidate_files"`
	AnalyzedFiles   int      `json:"analyzed_files"`
	AnalyzedPaths   []string `json:"analyzed_paths,omitempty"`
	UnanalyzedPaths []string `json:"unanalyzed_paths,omitempty"`
	// UnlistedPaths are the TypeScript sources under the root that no opened project lists: a file a project only imports
	// is analysed with it and is unlisted.
	UnlistedPaths []string `json:"unlisted_paths,omitempty"`
	// ListedFiles counts the files under the root that any opened project lists, whatever directory its tsconfig is in.
	ListedFiles int `json:"listed_files,omitempty"`
	// ListedJavaScriptPaths are the JavaScript-family files under the root that an opened project lists. Coach analyses
	// TypeScript only, so each is a first-party source no rule read; they are not candidates.
	ListedJavaScriptPaths []string `json:"listed_javascript_paths,omitempty"`
	// ImportedJavaScriptPaths are the first-party JavaScript-family files under the root that the TypeScript program holds
	// and no project lists, because a TypeScript file imports them (allowJs on). Each is in the program and read by no rule.
	ImportedJavaScriptPaths []string `json:"imported_javascript_paths,omitempty"`
	// JavaScriptImporters names, for an imported JavaScript file a relative import reached, the analysed files that import it,
	// so the cause can say which file brought the JavaScript in.
	JavaScriptImporters map[string][]string `json:"javascript_importers,omitempty"`
}

// canonicalRootScopes assumes Root is unique per Model. A duplicate Root is
// unsupported input with unspecified relative order.
func canonicalRootScopes(in []RootScope) []RootScope {
	if len(in) == 0 {
		return in
	}
	out := append([]RootScope(nil), in...)
	for i := range out {
		out[i].AnalyzedPaths = sortedStrings(out[i].AnalyzedPaths)
		out[i].UnanalyzedPaths = sortedStrings(out[i].UnanalyzedPaths)
		out[i].UnlistedPaths = sortedStrings(out[i].UnlistedPaths)
		out[i].ListedJavaScriptPaths = sortedStrings(out[i].ListedJavaScriptPaths)
		out[i].ImportedJavaScriptPaths = sortedStrings(out[i].ImportedJavaScriptPaths)
		out[i].JavaScriptImporters = sortedImporters(out[i].JavaScriptImporters)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Root < out[j].Root
	})
	return out
}

func sortedImporters(in map[string][]string) map[string][]string {
	if len(in) == 0 {
		return in
	}
	out := make(map[string][]string, len(in))
	for path, importers := range in {
		out[path] = sortedStrings(importers)
	}
	return out
}
