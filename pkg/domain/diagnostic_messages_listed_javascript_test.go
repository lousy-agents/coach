package domain

import (
	"strings"
	"testing"
)

// The default text of the cause that a project lists JavaScript is the remedy a reader acts on, so it must not name one
// that does not work: narrowing a policy's layers plays no part, and narrowing its roots works only where a tsconfig.json
// sits under the narrowed root (#1065).
func TestTheListedJavaScriptCauseNamesTheRemediesThatWork(t *testing.T) {
	message := DefaultDiagnosticMessage(DiagSourcesListedNotAnalysed)

	for _, want := range []string{"turn allowJs off", "convert the file to TypeScript", "with its own tsconfig.json that does not list the JavaScript", "tsc also stops copying the JavaScript to outDir", "no other route", "--fail-on-incomplete-coverage"} {
		if !strings.Contains(message, want) {
			t.Errorf("the default message must mention %q: %s", want, message)
		}
	}
	if strings.Contains(message, "layers") {
		t.Errorf("narrowing layers does not clear the cause, so the message must not name it: %s", message)
	}
}
