package tssetup

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestInstallCanChangeOnlyForAMissingCompilerWhoseDeclaredRangeAdmitsASupportedVersion(t *testing.T) {
	cases := []struct {
		name     string
		code     string
		declared string
		want     bool
	}{
		{"a range that admits the supported version, nothing installed", projectreadiness.GapTypescriptCompilerMissing, "~7.0.2", true},
		{"a caret range that admits it", projectreadiness.GapTypescriptCompilerMissing, "^7.0.0", true},
		{"an exact supported pin", projectreadiness.GapTypescriptCompilerMissing, "7.0.2", true},
		{"an x-range that admits it", projectreadiness.GapTypescriptCompilerMissing, "7.x", true},
		{"a compiler is installed but unsupported, whatever the range", projectreadiness.GapTypescriptVersionMismatch, "~7.0.2", false},
		{"a range that admits no supported version", projectreadiness.GapTypescriptCompilerMissing, "^5.4.0", false},
		{"nothing declared", projectreadiness.GapTypescriptCompilerMissing, "", false},
		{"a dist-tag", projectreadiness.GapTypescriptCompilerMissing, "latest", false},
		{"a workspace specifier", projectreadiness.GapTypescriptCompilerMissing, "workspace:*", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := installCanChange(projectreadiness.Check{Code: c.code, DeclaredVersion: c.declared}); got != c.want {
				t.Errorf("installCanChange(%s, declared %q) = %v, want %v", c.code, c.declared, got, c.want)
			}
		})
	}
}

func TestNoSetupChoiceDetailGivesTheReasonsWhereTheManifestContextCannotBeResolved(t *testing.T) {
	for _, reason := range []string{setupChoiceReasonManifestContextAmbiguous, setupChoiceReasonManifestContextUnresolved} {
		assertReasonsNotAnInstall(t, reason)
	}
}

func assertReasonsNotAnInstall(t *testing.T, reason string) {
	t.Helper()
	checks := projectreadiness.Checks{
		Compiler:       projectreadiness.Check{Code: projectreadiness.GapTypescriptCompilerMissing, DeclaredVersion: "7.0.2"},
		PackageManager: projectreadiness.Check{State: projectreadiness.Pass, Kind: "npm"},
	}
	menu := Menu{Withheld: []WithheldChoice{{Kind: ChoiceProjectPackage, Reason: reason}}}

	got := noSetupChoiceDetail(menu, checks)

	if strings.Contains(got, "Coach cannot install TypeScript") || !strings.Contains(got, reason) {
		t.Errorf("noSetupChoiceDetail(%s) = %q, want the reasons and no install instruction", reason, got)
	}
}
