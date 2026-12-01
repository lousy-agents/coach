package projectcheck

import (
	"reflect"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// TestAggregateReadinessKeepsPrepareCompilerWithVerifiedMiseChoice proves
// the seam mise version/config-hazard verification plugs into: a rejected
// project adapter never withholds prepare_compiler while a
// projectreadiness.MiseChoice reports a distinct, verified mise origin.
// Run now feeds aggregateReadiness a real
// tstoolchain.EvaluateMiseSetupChoices result (check.go); this test
// constructs that seam's input directly so aggregateReadiness's own
// contract is proven independently of mise's actual availability in the
// test environment.
func TestAggregateReadinessKeepsPrepareCompilerWithVerifiedMiseChoice(t *testing.T) {
	checks := projectreadiness.Checks{
		Compiler:       projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapTypescriptCompilerMissing},
		PackageManager: projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapPackageManagerVersionUnsupported, Kind: "yarn"},
	}
	miseChoices := []projectreadiness.MiseChoice{{Kind: "mise_project", Verified: true}}

	status, gaps, nextActions, _ := aggregateReadiness(checks, false, miseChoices)

	if status != projectreadiness.StatusNeedsPrerequisite {
		t.Fatalf("status = %q, want %q", status, projectreadiness.StatusNeedsPrerequisite)
	}
	wantGaps := []projectreadiness.Gap{
		{Code: projectreadiness.GapTypescriptCompilerMissing},
		{Code: projectreadiness.GapPackageManagerVersionUnsupported, PackageManagerKind: "yarn"},
	}
	if !reflect.DeepEqual(gaps, wantGaps) {
		t.Fatalf("gaps = %#v, want %#v", gaps, wantGaps)
	}

	prepare, ok := findNextAction(nextActions, projectreadiness.NextActionPrepareCompiler)
	if !ok {
		t.Fatalf("prepare_compiler missing from %#v, want it present with the verified mise choice", nextActions)
	}
	if !reflect.DeepEqual(prepare.Choices, []string{"mise_project"}) {
		t.Fatalf("prepare_compiler.Choices = %#v, want [mise_project] (the rejected yarn adapter must not appear)", prepare.Choices)
	}

	resolve, ok := findNextAction(nextActions, projectreadiness.NextActionResolvePackageManager)
	if !ok {
		t.Fatalf("resolve_package_manager missing from %#v", nextActions)
	}
	if resolve.PackageManagerKind != "yarn" {
		t.Fatalf("resolve_package_manager.PackageManagerKind = %q, want %q", resolve.PackageManagerKind, "yarn")
	}
}

func findNextAction(actions []projectreadiness.NextAction, kind string) (projectreadiness.NextAction, bool) {
	for _, action := range actions {
		if action.Kind == kind {
			return action, true
		}
	}
	return projectreadiness.NextAction{}, false
}

func TestAggregateReadinessKeepsPrepareCompilerAsAnInstructionWhenNoChoiceVerified(t *testing.T) {
	checks := projectreadiness.Checks{
		Compiler:       projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapTypescriptCompilerMissing},
		PackageManager: projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapPackageManagerVersionUnsupported, Kind: "yarn"},
	}

	_, _, nextActions, _ := aggregateReadiness(checks, false, nil)

	action, ok := findNextAction(nextActions, projectreadiness.NextActionPrepareCompiler)
	if !ok {
		t.Fatalf("prepare_compiler missing from %#v, want it kept as an instruction", nextActions)
	}
	if action.Executable || len(action.Choices) != 0 {
		t.Fatalf("prepare_compiler = %#v, want not executable with no choice: no installation choice is verified", action)
	}
}

// A project package manager is a verified installation choice only when the manifest declares exactly one exact
// supported version, which is the one shape where its install lands a supported compiler. Each clause flips alone.
func TestPrepareCompilerIsExecutableOnlyForAnInstallableDeclaration(t *testing.T) {
	cases := []struct {
		name       string
		declared   string
		executable bool
	}{
		{"an exact supported version", "7.0.2", true},
		{"a range around the supported version", "^7.0.2", false},
		{"a range of another major", "^5", false},
		{"an exact version outside the supported set", "5.9.3", false},
		{"no declaration", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checks := projectreadiness.Checks{
				Compiler:       projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapTypescriptVersionMismatch, DeclaredVersion: c.declared},
				PackageManager: projectreadiness.Check{State: projectreadiness.Pass, Kind: "npm"},
			}

			_, _, nextActions, _ := aggregateReadiness(checks, false, nil)

			action, ok := findNextAction(nextActions, projectreadiness.NextActionPrepareCompiler)
			if !ok {
				t.Fatalf("prepare_compiler missing from %#v", nextActions)
			}
			if action.Executable != c.executable {
				t.Errorf("executable = %v, want %v for declaration %q: %#v", action.Executable, c.executable, c.declared, action)
			}
			if got := len(action.Choices) > 0; got != c.executable {
				t.Errorf("choices = %v, want some = %v for declaration %q", action.Choices, c.executable, c.declared)
			}
		})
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
