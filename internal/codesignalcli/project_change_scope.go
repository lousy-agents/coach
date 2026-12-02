package codesignalcli

import (
	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	projectChangeProductionScope = "production"
	projectChangeTestOnlyScope   = "test_only"
)

// stampProjectChangeScopes sets each change's source_scope from its anchor file: test_only when the classifier names the
// file a test, production otherwise. Under the default scope no change anchored at a test file reaches here, because the
// model the rules read leaves such files out; under --scope all the stamp is what tells a test finding from the rest.
func stampProjectChangeScopes(changes []codesignal.ProjectChange, testOnly func(path string) bool) []codesignal.ProjectChange {
	if len(changes) == 0 {
		return changes
	}
	stamped := append([]codesignal.ProjectChange(nil), changes...)
	for i := range stamped {
		stamped[i].SourceScope = projectChangeProductionScope
		if testOnly != nil && testOnly(stamped[i].PrimaryAnchor.Path) {
			stamped[i].SourceScope = projectChangeTestOnlyScope
		}
	}
	return stamped
}
