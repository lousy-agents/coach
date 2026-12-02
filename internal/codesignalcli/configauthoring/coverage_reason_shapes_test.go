package configauthoring

import "testing"

func TestCompilerUndeterminedReasonShapes(t *testing.T) {
	tests := []struct {
		name  string
		check CompilerReadiness
		want  string
	}{
		{"a usable compiler gives no reason", CompilerReadiness{Passed: true}, ""},
		{"a check that did not pass and named no code", CompilerReadiness{}, "the TypeScript compiler check did not pass"},
		{"a code alone", CompilerReadiness{Code: "typescript_compiler_broken"}, "the TypeScript compiler check reports typescript_compiler_broken"},
		{"a missing compiler names the next step", CompilerReadiness{Code: "typescript_compiler_missing"}, "the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage"},
		{
			"a code with the version found and the supported versions",
			CompilerReadiness{Code: "typescript_version_mismatch", FoundVersion: "4.9.5", SupportedVersions: []string{"7.0.2"}},
			"the TypeScript compiler check reports typescript_version_mismatch, found 4.9.5, supported 7.0.2",
		},
	}
	for _, tt := range tests {
		if got := compilerUndeterminedReason(tt.check); got != tt.want {
			t.Errorf("%s: compilerUndeterminedReason = %q, want %q", tt.name, got, tt.want)
		}
	}
}
