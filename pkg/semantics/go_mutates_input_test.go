package semantics

import (
	"context"
	"testing"
)

// Writes through one parameter of one function are one finding, which covers
// every write at its own source location and reports them in source order.
func TestGoMutatesInput_WritesThroughOneParameterAreOneFinding(t *testing.T) {
	source := []byte(`package main

type Config struct {
	Name string
	Age  int
}

func f(cfg *Config) {
	cfg.Name = "x"
	cfg.Age = 1
	cfg.Name = "y"
}
`)
	root, closeTree := mustParseGo(t, source)
	defer closeTree()

	_, findings := computeGoFeatures(root, source)

	if got := countMutatesInputFindings(findings, "f:cfg"); got != 1 {
		t.Fatalf("computeGoFeatures findings for %q: got %d mutates_input findings named %q, want 1 (one per function and parameter); findings=%+v", source, got, "f:cfg", findings)
	}
	finding := mutatesInputFinding(findings, "f:cfg")
	var sites []string
	for _, site := range finding.RelatedLocations {
		sites = append(sites, siteText(source, site))
	}
	want := []string{"cfg.Name", "cfg.Age", "cfg.Name"}
	if len(sites) != len(want) {
		t.Fatalf("RelatedLocations text: got %q, want %q", sites, want)
	}
	for i := range want {
		if sites[i] != want[i] {
			t.Errorf("RelatedLocations[%d] text: got %q, want %q", i, sites[i], want[i])
		}
	}
	if finding.Location != finding.RelatedLocations[0] {
		t.Errorf("Location: got %+v, want the first write %+v", finding.Location, finding.RelatedLocations[0])
	}
	if finding.Evidence != "writes through parameter cfg" {
		t.Errorf("Evidence: got %q, want %q, which names no write so that adding one leaves the finding's identity as it was", finding.Evidence, "writes through parameter cfg")
	}
}

// Two methods of one name on different receivers each write through a
// parameter of one name. They are two declarations, so they are two findings
// even though both are named "Apply:x".
func TestGoMutatesInput_SameNamedMethodsAreSeparateFindings(t *testing.T) {
	source := []byte(`package main

type A struct{}
type B struct{}
type X struct{ N int }

func (a *A) Apply(x *X) {
	x.N = 1
}

func (b *B) Apply(x *X) {
	x.N = 2
}
`)
	root, closeTree := mustParseGo(t, source)
	defer closeTree()

	_, findings := computeGoFeatures(root, source)

	if got := countMutatesInputFindings(findings, "Apply:x"); got != 2 {
		t.Fatalf("computeGoFeatures findings for %q: got %d mutates_input findings named %q, want 2 (one per declaration); findings=%+v", source, got, "Apply:x", findings)
	}
}

// One function that writes through two parameters has one finding for each.
func TestGoMutatesInput_EachParameterIsItsOwnFinding(t *testing.T) {
	source := []byte(`package main

func both(items []int, tags map[string]string) {
	items[0] = 1
	tags["k"] = "v"
	items[1] = 2
}
`)
	root, closeTree := mustParseGo(t, source)
	defer closeTree()

	_, findings := computeGoFeatures(root, source)

	if got := mutatesInputFinding(findings, "both:items"); got == nil || len(got.RelatedLocations) != 2 {
		t.Errorf("finding %q: got %+v, want one finding with the two writes to items", "both:items", got)
	}
	if got := mutatesInputFinding(findings, "both:tags"); got == nil || len(got.RelatedLocations) != 1 {
		t.Errorf("finding %q: got %+v, want one finding with the one write to tags", "both:tags", got)
	}
}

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
