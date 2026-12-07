package domain

import (
	"strings"
	"testing"
)

// The default text of the cause that a project lists JavaScript says the fact and the limit, and offers no route that does
// not cover the files: an edit to what a tsconfig.json lists, or to its allowJs, leaves a file in the program or in the build
// (#1180).
func TestTheListedJavaScriptCauseStatesTheLimitAndOffersNoRoute(t *testing.T) {
	message := DefaultDiagnosticMessage(DiagSourcesListedNotAnalysed)

	if !strings.Contains(message, "converting that JavaScript to TypeScript, with the new file listed by a tsconfig, is the only change that covers it") {
		t.Errorf("the default message must name converting the file to TypeScript, with the new file listed by a tsconfig, as the only change that covers it: %s", message)
	}
	for _, offered := range []string{"include", "exclude", "allowJs", "narrow", "layers", "--fail-on-incomplete-coverage"} {
		if strings.Contains(message, offered) {
			t.Errorf("the default message must not offer %q: %s", offered, message)
		}
	}
}
