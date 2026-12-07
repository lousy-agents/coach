package render

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestTheTextSaysWhichLinkLeadsOutWhenTheProjectsCompilerWasNotRun(t *testing.T) {
	result := projectreadiness.Result{Warnings: []projectreadiness.Warning{
		{Code: projectreadiness.WarnProjectCompilerNotRun, Root: "node_modules", Cause: projectreadiness.RefusalCauseLeavesRepository},
	}}

	text := ReadinessText(&result)

	want := "\n  project_compiler_not_run (node_modules leads outside the repository, so Coach did not run it)\n"
	if !strings.Contains(text, want) {
		t.Errorf("text does not contain %q:\n%s", want, text)
	}
}

func TestTheTextEscapesAControlCharacterInTheRefusedPath(t *testing.T) {
	result := projectreadiness.Result{Warnings: []projectreadiness.Warning{
		{Code: projectreadiness.WarnProjectCompilerNotRun, Root: "node_modules\x1b[2J", Cause: projectreadiness.RefusalCauseLeavesRepository},
	}}

	if text := ReadinessText(&result); strings.Contains(text, "\x1b") {
		t.Errorf("text carries a raw escape:\n%q", text)
	}
}
