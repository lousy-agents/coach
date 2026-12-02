package configauthoring

import "github.com/lousy-agents/coach/pkg/projectmodel"

// writeSuggestion writes candidate to the --output path when one was passed, and otherwise to the default policy path,
// creating its directory first. It returns the repository-relative path written.
func writeSuggestion(root, cleanOutput, outputPath string, outputSet bool, revisionSHA string, result projectmodel.RootDiscoveryResult, candidate []byte) (string, SuggestionResult, bool) {
	if outputSet {
		fail, ok := writeSuggestCandidate(root, cleanOutput, outputPath, true, revisionSHA, result, candidate)
		return cleanOutput, fail, ok
	}
	if err := EnsureDefaultSuggestConfigDir(root); err != nil {
		return "", suggestFailureAfterDiscovery(revisionSHA, result, SuggestDiagOutputInvalid, DefaultSuggestConfigRel, err.Error()), false
	}
	fail, ok := writeSuggestCandidate(root, DefaultSuggestConfigRel, DefaultSuggestConfigRel, false, revisionSHA, result, candidate)
	return DefaultSuggestConfigRel, fail, ok
}
