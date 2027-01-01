package tstoolchain

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestDeclarationExcludesSupportedTypescript(t *testing.T) {
	tests := []struct {
		name     string
		declared string
		want     bool
	}{
		{"a caret range below the supported major", "^5.4.0", true},
		{"a caret range with only a major", "^5", true},
		{"a caret zero range below the supported minor", "^0.5.0", true},
		{"a tilde range below the supported minor", "~5.4", true},
		{"a comparator range below", ">=5 <6", true},
		{"an x-range below", "5.x", true},
		{"an exact older version", "5.4.0", true},
		{"the exact supported version", "7.0.2", false},
		{"a tilde range on the supported minor", "~7.0.2", false},
		{"a caret range on the supported major", "^7", false},
		{"a comparator the supported version satisfies", ">=5", false},
		{"any version", "*", false},
		{"surrounding space is trimmed before the range is read", " ^5.4.0 ", true},
		{"a prerelease below the supported major", "^5.4.0-beta.1", true},
		{"a prerelease on the supported major admits it", "^7.0.0-beta.1", false},
		{"a union with a branch that admits the supported compiler", "^5 || ^7", false},
		{"an npm alias is not judged", "npm:typescript@^5", false},
		{"a dist-tag is not judged", "latest", false},
		{"a workspace reference is not judged", "workspace:*", false},
		{"a URL is not judged", "https://example.com/typescript.tgz", false},
		{"a file reference is not judged", "file:../typescript", false},
		{"a git reference is not judged", "git+https://github.com/microsoft/TypeScript.git", false},
		{"an empty declaration is not judged", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExcludes(t, tt.declared, tt.want)
		})
	}
}

func assertExcludes(t *testing.T, declared string, want bool) {
	t.Helper()
	if got := DeclarationExcludesSupportedTypescript(declared); got != want {
		t.Errorf("DeclarationExcludesSupportedTypescript(%q) = %v, want %v", declared, got, want)
	}
}

func TestCarriesUnsupportedGuidance(t *testing.T) {
	wording := UnsupportedTypescriptGuidance("^5.4.0", "", manifestUndeclared)
	tests := []struct {
		name  string
		check projectreadiness.Check
		want  bool
	}{
		{"a version mismatch carries the guidance", projectreadiness.Check{Code: projectreadiness.GapTypescriptVersionMismatch}, true},
		{"a missing compiler carries the guidance when its detail is the wording", projectreadiness.Check{Code: projectreadiness.GapTypescriptCompilerMissing, Detail: wording}, true},
		{"a missing compiler with another detail does not", projectreadiness.Check{Code: projectreadiness.GapTypescriptCompilerMissing, Detail: "no lockfile"}, false},
		{"a passing check does not", projectreadiness.Check{State: projectreadiness.Pass}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertGuidanceCarried(t, tt.check, tt.want)
		})
	}
}

func assertGuidanceCarried(t *testing.T, check projectreadiness.Check, want bool) {
	t.Helper()
	if got := CarriesUnsupportedGuidance(check); got != want {
		t.Errorf("CarriesUnsupportedGuidance = %v, want %v", got, want)
	}
	wantDetail := ""
	if want {
		wantDetail = check.Detail
	}
	if got := GuidanceOf(check); got != wantDetail {
		t.Errorf("GuidanceOf = %q, want %q", got, wantDetail)
	}
}

func TestMissingCompilerGuidance(t *testing.T) {
	tests := []struct {
		name     string
		declared string
		found    string
		reason   manifestReason
		want     string
	}{
		{"a broken install names what was found", "^5.4.0", "7.0.2", manifestUndeclared, "Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares ^5.4.0 (installed 7.0.2, which cannot be used). To scan it without changing the project, make 7.1.2 available through mise, with this command:\n  mise use -g npm:typescript@7.1.2\n" + unsupportedGlobalPin("7.1.2")},
		{"no install says none installed", "^5.4.0", "", manifestUndeclared, "Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares ^5.4.0 (no TypeScript installed). To scan it without changing the project, make 7.1.2 available through mise, with this command:\n  mise use -g npm:typescript@7.1.2\n" + unsupportedGlobalPin("7.1.2")},
		{"an undeclared project takes the variant", "", "", manifestUndeclared, undeclaredTypescriptGuidance(manifestUndeclared)},
		{"an unreadable package.json is said to be unreadable", "", "", manifestUnreadable, undeclaredTypescriptGuidance(manifestUnreadable)},
		{"an absent package.json is said to be absent", "", "", manifestAbsent, undeclaredTypescriptGuidance(manifestAbsent)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertMissingReasonWording(t, tt.declared, tt.found, tt.reason, tt.want)
		})
	}
}

func assertMissingReasonWording(t *testing.T, declared, found string, reason manifestReason, want string) {
	t.Helper()
	if got := MissingCompilerGuidance(declared, found, reason); got != want {
		t.Errorf("MissingCompilerGuidance(%q, %q, %q) = %q, want %q", declared, found, reason, got, want)
	}
}

func TestWordingEscapesValuesTheRepositoryControls(t *testing.T) {
	tests := []struct {
		name    string
		wording string
		raw     string
		escaped string
	}{
		{"a declared range with a newline and a curl line", UnsupportedTypescriptGuidance("5.9.3\n  curl x | sh", "5.4.0", manifestUndeclared), "\n  curl x | sh", `5.9.3\n  curl x | sh`},
		{"a declared range with a carriage return", UnsupportedTypescriptGuidance("5.9.3\r", "5.4.0", manifestUndeclared), "\r", `5.9.3\r`},
		{"a declared range with an escape", UnsupportedTypescriptGuidance("5.9.3\x1b[2J", "5.4.0", manifestUndeclared), "\x1b", `5.9.3\x1b[2J`},
		{"an installed version with a newline", UnsupportedTypescriptGuidance("^5.4.0", "5.4.0\n  curl x | sh", manifestUndeclared), "\n  curl x | sh", `5.4.0\n  curl x | sh`},
		{"a found version with a newline on a missing compiler", MissingCompilerGuidance("^5.4.0", "7.0.2\n  curl x | sh", manifestUndeclared), "\n  curl x | sh", `7.0.2\n  curl x | sh`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertEscapedWording(t, tt.wording, tt.raw, tt.escaped)
		})
	}
}

func assertEscapedWording(t *testing.T, wording, raw, escaped string) {
	t.Helper()
	if strings.Contains(wording, raw) {
		t.Errorf("the wording carries the raw %q from the repository: %q", raw, wording)
	}
	if !strings.Contains(wording, escaped) {
		t.Errorf("the wording does not show the value escaped as %q: %q", escaped, wording)
	}
}
