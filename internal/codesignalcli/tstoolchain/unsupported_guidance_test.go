package tstoolchain

import (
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
		{"a dist-tag is not judged", "latest", false},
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
	wording := UnsupportedTypescriptGuidance("^5.4.0", "")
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
