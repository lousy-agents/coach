package projectcheck

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// A project package manager is a verified installation choice only when the manifest declares one of the supported
// versions. Each clause flips alone.
func TestPrepareCompilerIsExecutableOnlyForAnInstallableDeclaration(t *testing.T) {
	cases := []struct {
		name       string
		declared   string
		executable bool
	}{
		{"a supported version", "7.0.2", true},
		{"a range around the supported version", "^7.0.2", false},
		{"a range of another major", "^5", false},
		{"an exact version outside the supported set", "5.9.3", false},
		{"no declaration", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireExecutableFor(t, c.declared, c.executable) })
	}
}

func requireExecutableFor(t *testing.T, declared string, executable bool) {
	t.Helper()
	checks := projectreadiness.Checks{
		Compiler:       projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapTypescriptVersionMismatch, DeclaredVersion: declared},
		PackageManager: projectreadiness.Check{State: projectreadiness.Pass, Kind: "npm"},
	}

	_, _, nextActions, _ := aggregateReadiness(checks, false, nil)

	action, ok := findNextAction(nextActions, projectreadiness.NextActionPrepareCompiler)
	if !ok || action.Executable != executable || (len(action.Choices) > 0) != executable {
		t.Errorf("prepare_compiler = %#v (found %v), want executable %v with choices exactly when executable, for declaration %q", action, ok, executable, declared)
	}
}

// A verified mise scope is an installation choice whatever the manifest declares.
func TestPrepareCompilerIsExecutableForAVerifiedMiseScopeWhateverTheManifestDeclares(t *testing.T) {
	checks := projectreadiness.Checks{
		Compiler:       projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapTypescriptVersionMismatch, DeclaredVersion: "^5"},
		PackageManager: projectreadiness.Check{State: projectreadiness.Pass, Kind: "npm"},
	}
	mise := []projectreadiness.MiseChoice{{Kind: "mise_project", Verified: true}, {Kind: "mise_global"}}

	_, _, nextActions, _ := aggregateReadiness(checks, false, mise)

	action, ok := findNextAction(nextActions, projectreadiness.NextActionPrepareCompiler)
	if !ok || !action.Executable || len(action.Choices) != 1 || action.Choices[0] != "mise_project" {
		t.Fatalf("prepare_compiler = %#v, want executable with the one verified mise scope", action)
	}
}
