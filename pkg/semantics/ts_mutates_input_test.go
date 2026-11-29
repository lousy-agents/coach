package semantics

import (
	"testing"
)

// mustFindTSMutatesInput asserts findings contains exactly one
// "mutates_input" Finding and returns it.
func mustFindTSMutatesInput(t *testing.T, source string, findings []Finding) Finding {
	t.Helper()
	var got []Finding
	for _, f := range findings {
		if f.Kind == "mutates_input" {
			got = append(got, f)
		}
	}
	if len(got) != 1 {
		t.Fatalf("computeTSFeatures for %q: got %d mutates_input findings (%+v), want exactly 1", source, len(got), findings)
	}
	return got[0]
}

// mutatesInputFindingNamed returns the first mutates_input Finding in
// findings that has the name and covers a write whose source text is site, or
// nil if none does.
func mutatesInputFindingNamed(source string, findings []Finding, name, site string) *Finding {
	for i := range findings {
		if findings[i].Kind != "mutates_input" || findings[i].Name != name {
			continue
		}
		for _, write := range findings[i].RelatedLocations {
			if siteText([]byte(source), write) == site {
				return &findings[i]
			}
		}
	}
	return nil
}

// Regression guard: existing tight_coupling behavior must remain
// unaffected by mutates_input detection sharing the same walk -- a
// constructor's `this.x = new Y()` still yields exactly one tight_coupling
// finding and no mutates_input finding, even though the constructor also
// has an identifier-bound parameter.
func TestTSMutatesInput_DoesNotInterfereWithTightCoupling(t *testing.T) {
	source := `class C {
	constructor(cfg) {
		this.svc = new HttpClient(cfg);
	}
}
`
	root, closeTree := mustParseTS(t, []byte(source))
	defer closeTree()

	_, findings := computeTSFeatures(root, []byte(source))

	var tightCoupling, mutatesInput int
	for _, f := range findings {
		switch f.Kind {
		case "tight_coupling":
			tightCoupling++
		case "mutates_input":
			mutatesInput++
		}
	}
	if tightCoupling != 1 {
		t.Errorf("tight_coupling findings = %d, want 1", tightCoupling)
	}
	if mutatesInput != 0 {
		t.Errorf("mutates_input findings = %d, want 0 (constructor body only reads cfg, never writes through it)", mutatesInput)
	}
}

// AC6, nested attribution: a nested arrow function that mutates the outer
// function's parameter (without itself declaring a same-named parameter)
// must have the finding attributed to the OUTER function's name.
func TestTSMutatesInput_NestedFunctionAttributesToOuterOwner(t *testing.T) {
	source := `function outer(p) {
	const helper = () => {
		p.x = 1;
	};
	helper();
}
`
	root, closeTree := mustParseTS(t, []byte(source))
	defer closeTree()

	_, findings := computeTSFeatures(root, []byte(source))
	got := mustFindTSMutatesInput(t, source, findings)

	if got.Name != "outer:p" {
		t.Errorf("Finding.Name = %q, want %q (nested arrow's mutation of outer's parameter attributes to outer)", got.Name, "outer:p")
	}
}

// AC6, shadowing: a nested function that redeclares a parameter with the
// same name as an outer function's parameter, and mutates its OWN
// parameter, must have the finding attributed to the INNER function, not
// the outer one.
func TestTSMutatesInput_ShadowedParameterAttributesToInnerOwner(t *testing.T) {
	source := `function outer(p) {
	function inner(p) {
		p.z = 3;
	}
	inner(p);
}
`
	root, closeTree := mustParseTS(t, []byte(source))
	defer closeTree()

	_, findings := computeTSFeatures(root, []byte(source))
	got := mustFindTSMutatesInput(t, source, findings)

	if got.Name != "inner:p" {
		t.Errorf("Finding.Name = %q, want %q (inner function's own parameter shadows outer's same-named parameter)", got.Name, "inner:p")
	}
}

// Writes through one parameter of one function are one finding that covers
// every write, in source order.
func TestTSMutatesInput_WritesThroughOneParameterAreOneFinding(t *testing.T) {
	source := `function reset(row) {
	row.seen = true;
	row.count = 0;
	row.count += 1;
}
`
	root, closeTree := mustParseTS(t, []byte(source))
	defer closeTree()

	_, findings := computeTSFeatures(root, []byte(source))
	got := mustFindTSMutatesInput(t, source, findings)

	var sites []string
	for _, site := range got.RelatedLocations {
		sites = append(sites, siteText([]byte(source), site))
	}
	want := []string{"row.seen", "row.count", "row.count"}
	if len(sites) != len(want) {
		t.Fatalf("RelatedLocations text: got %q, want %q", sites, want)
	}
	for i := range want {
		if sites[i] != want[i] {
			t.Errorf("RelatedLocations[%d] text: got %q, want %q", i, sites[i], want[i])
		}
	}
	if got.Location != got.RelatedLocations[0] {
		t.Errorf("Location: got %+v, want the first write %+v", got.Location, got.RelatedLocations[0])
	}
}

// Two anonymous callbacks under one function share the name
// "markBoth/<func lit>" and the parameter name "row". They are two
// declarations, so they are two findings.
func TestTSMutatesInput_SameNamedAnonymousFunctionsAreSeparateFindings(t *testing.T) {
	source := `function markBoth(rows, more) {
	rows.forEach((row) => {
		row.seen = true;
	});
	more.forEach((row) => {
		row.seen = true;
	});
}
`
	root, closeTree := mustParseTS(t, []byte(source))
	defer closeTree()

	_, findings := computeTSFeatures(root, []byte(source))

	count := 0
	for _, f := range findings {
		if f.Kind == "mutates_input" && f.Name == "markBoth/<func lit>:row" {
			count++
		}
	}
	if count != 2 {
		t.Errorf("computeTSFeatures for %q: got %d mutates_input findings named %q, want 2 (one per anonymous function); findings=%+v", source, count, "markBoth/<func lit>:row", findings)
	}
}

// A closure's write to an outer function's parameter belongs to the outer
// function's finding for that parameter.
func TestTSMutatesInput_ClosureWriteJoinsTheOuterFunctionsFinding(t *testing.T) {
	source := `function outer(row) {
	row.a = 1;
	[1].forEach(() => {
		row.b = 2;
	});
}
`
	root, closeTree := mustParseTS(t, []byte(source))
	defer closeTree()

	_, findings := computeTSFeatures(root, []byte(source))
	got := mustFindTSMutatesInput(t, source, findings)

	if len(got.RelatedLocations) != 2 {
		t.Errorf("RelatedLocations: got %d writes, want the writes in outer and in its closure; finding=%+v", len(got.RelatedLocations), got)
	}
}
