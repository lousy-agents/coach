package codesignal

import "testing"

func TestRequiredCoverageIncompleteOnlyForUnreadSource(t *testing.T) {
	tests := []struct {
		name string
		diag Diagnostic
		want bool
	}{
		{"python source", Diagnostic{Path: "tool.py", Kind: "unsupported_language"}, true},
		{"empty go source", Diagnostic{Path: "empty.go", Kind: "empty_content"}, true},
		{"empty typescript module", Diagnostic{Path: "src/empty.ts", Kind: "empty_content"}, false},
		{"empty tsx module", Diagnostic{Path: "src/empty.tsx", Kind: "empty_content"}, false},
		{"empty javascript module", Diagnostic{Path: "src/empty.js", Kind: "empty_content"}, false},
		{"unreadable typescript source", Diagnostic{Path: "src/big.ts", Kind: "file_too_large"}, true},
		{"markdown", Diagnostic{Path: "README.md", Kind: "unsupported_language"}, false},
		{"rename continuity outside the analyzed files", Diagnostic{Path: "new.go", Kind: "continuity_not_determined"}, false},
		{"unsupported language on a pathless diagnostic", Diagnostic{Kind: "unsupported_language"}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := &Report{Diagnostics: []Diagnostic{test.diag}, Summary: Summary{FilesUnanalyzed: 1}}
			if got := RequiredCoverageIncomplete(report); got != test.want {
				t.Fatalf("RequiredCoverageIncomplete = %v, want %v", got, test.want)
			}
		})
	}
}
