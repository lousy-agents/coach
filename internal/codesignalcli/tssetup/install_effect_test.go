package tssetup

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestInstallCanChangeOnlyWhenTheDeclaredRangeAdmitsASupportedVersionTheInstalledOneDoesNotSatisfy(t *testing.T) {
	cases := []struct {
		name      string
		declared  string
		installed string
		want      bool
	}{
		{"a range that admits the supported version, nothing installed", "~7.0.2", "", true},
		{"a caret range that admits it", "^7.0.0", "", true},
		{"an exact supported pin, an older compiler installed", "7.0.2", "5.4.0", true},
		{"an x-range that admits it", "7.x", "", true},
		{"a range that admits it, which the installed compiler already satisfies", "~7.0.2", "7.0.99", false},
		{"a range that admits no supported version", "^5.4.0", "", false},
		{"nothing declared", "", "", false},
		{"a dist-tag", "latest", "", false},
		{"a workspace specifier", "workspace:*", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			compiler := projectreadiness.Check{DeclaredVersion: c.declared, FoundVersion: c.installed}
			if got := installCanChange(compiler); got != c.want {
				t.Errorf("installCanChange(declared %q, installed %q) = %v, want %v", c.declared, c.installed, got, c.want)
			}
		})
	}
}

func TestNoSetupChoiceDetailGivesTheReasonsWhereTheManifestContextCannotBeResolved(t *testing.T) {
	checks := projectreadiness.Checks{
		Compiler:       projectreadiness.Check{DeclaredVersion: "7.0.2"},
		PackageManager: projectreadiness.Check{State: projectreadiness.Pass, Kind: "npm"},
	}
	for _, reason := range []string{setupChoiceReasonManifestContextAmbiguous, setupChoiceReasonManifestContextUnresolved} {
		menu := Menu{Withheld: []WithheldChoice{{Kind: ChoiceProjectPackage, Reason: reason}}}

		got := noSetupChoiceDetail(menu, checks)

		if strings.Contains(got, "Coach cannot install TypeScript") || !strings.Contains(got, reason) {
			t.Errorf("noSetupChoiceDetail(%s) = %q, want the reasons and no install instruction", reason, got)
		}
	}
}
