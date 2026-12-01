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
		{"a code alone", CompilerReadiness{Code: "typescript_compiler_missing"}, "the TypeScript compiler check reports typescript_compiler_missing"},
		{
			"a code with the version found and the supported versions",
			CompilerReadiness{Code: "typescript_version_mismatch", FoundVersion: "4.9.5", SupportedVersions: []string{"7.0.2"}},
			"the TypeScript compiler check reports typescript_version_mismatch, found 4.9.5, supported 7.0.2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compilerUndeterminedReason(tt.check); got != tt.want {
				t.Fatalf("compilerUndeterminedReason = %q, want %q", got, tt.want)
			}
		})
	}
}
