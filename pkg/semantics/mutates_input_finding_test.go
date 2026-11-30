package semantics

import "testing"

// The finding keeps its writes in source order, whatever order they arrive in, and anchors itself at the first.
func TestMutatesInputFindings_RecordKeepsWritesInSourceOrderAndAnchorsAtTheFirst(t *testing.T) {
	source := []byte("package main\n\nvar a = 1\n\nvar b = 2\n")
	root, closeTree := mustParseGo(t, source)
	defer closeTree()
	first, second := root.Child(1), root.Child(2)
	group := mutatesInputGroup{declaration: 1, paramName: "p"}

	var groups mutatesInputFindings
	findings := groups.record(nil, group, "f", second, resultShapeNone)
	findings = groups.record(findings, group, "f", first, resultShapeNone)

	if len(findings) != 1 {
		t.Fatalf("findings: got %d, want one for the group: %+v", len(findings), findings)
	}
	got := findings[0]
	if len(got.RelatedLocations) != 2 || got.RelatedLocations[0] != locationFromNode(first) || got.RelatedLocations[1] != locationFromNode(second) {
		t.Errorf("RelatedLocations: got %+v, want the earlier write then the later", got.RelatedLocations)
	}
	if got.Location != locationFromNode(first) {
		t.Errorf("Location: got %+v, want the earlier write %+v", got.Location, locationFromNode(first))
	}
}

// A write at a span the finding already covers is not a second write.
func TestMutatesInputFindings_RecordDoesNotCountOneSpanTwice(t *testing.T) {
	source := []byte("package main\n\nvar a = 1\n")
	root, closeTree := mustParseGo(t, source)
	defer closeTree()
	site := root.Child(1)
	group := mutatesInputGroup{declaration: 1, paramName: "p"}

	var groups mutatesInputFindings
	findings := groups.record(nil, group, "f", site, resultShapeNone)
	findings = groups.record(findings, group, "f", site, resultShapeNone)

	if len(findings) != 1 || len(findings[0].RelatedLocations) != 1 {
		t.Errorf("findings: got %+v, want one finding with one write", findings)
	}
}
