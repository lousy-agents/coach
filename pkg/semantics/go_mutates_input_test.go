package semantics

import (
	"context"
	"testing"
)

// AC-6: computeGoFeatures is only reached from AnalyzeBytes on a clean parse
// (analyzer.go returns a partial Result on root.HasError() before ever
// calling spec.computeFeatures), so a file with syntax errors can never
// produce mutates_input findings. Verified at the AnalyzeBytes level,
// matching the existing syntax-error test pattern used elsewhere in this
// package.
func TestGoMutatesInput_SyntaxErrorEmitsNoFindings(t *testing.T) {
	source := []byte(`package main

func f(cfg *Config) {
	cfg.Name =
}
`)
	a := mustNewAnalyzer(t)
	result, err := a.AnalyzeBytes(context.Background(), FileInput{
		Path:     "f.go",
		Language: LanguageGo,
		Content:  source,
	})
	if err == nil {
		t.Fatalf("AnalyzeBytes for syntactically invalid source %q: got nil err, want a syntax error", source)
	}
	if result == nil {
		t.Fatalf("AnalyzeBytes for syntactically invalid source %q: got nil result, want a partial Result", source)
	}
	if result.ParseStatus != ParseStatus("syntax_errors") {
		t.Errorf("AnalyzeBytes for syntactically invalid source %q: ParseStatus = %q, want %q", source, result.ParseStatus, "syntax_errors")
	}
	if len(result.Findings) != 0 {
		t.Errorf("AnalyzeBytes for syntactically invalid source %q: Findings = %+v, want empty", source, result.Findings)
	}
}

// A pointer-typed receiver mutated through a selector is not a declared
// parameter (the issue explicitly scopes this feature to parameters, not
// receivers), so a method mutating only its receiver must not emit a
// mutates_input finding.
func TestGoMutatesInput_ReceiverMutationIsNotAParameter(t *testing.T) {
	source := []byte(`package main

type T struct {
	Name string
}

func (t *T) Method() {
	t.Name = "x"
}
`)
	root, closeTree := mustParseGo(t, source)
	defer closeTree()

	_, findings := computeGoFeatures(root, source)

	for _, f := range findings {
		if f.Kind == "mutates_input" {
			t.Errorf("computeGoFeatures findings for receiver-only mutation %q: want no mutates_input findings (receiver is not a parameter), got %+v", source, findings)
		}
	}
}
