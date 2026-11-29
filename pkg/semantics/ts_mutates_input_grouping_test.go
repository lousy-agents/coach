package semantics

import "testing"

// coversWrite reports whether one of the finding's writes has the source text site.
func coversWrite(finding Finding, source, site string) bool {
	for _, write := range finding.RelatedLocations {
		if siteText([]byte(source), write) == site {
			return true
		}
	}
	return false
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
