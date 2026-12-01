package projectmodel

import "testing"

// An empty TypeScript source is a valid module with nothing to analyse, so it is not named and leaves the model complete,
// whatever the Go side says of an empty Go file.
func TestAnEmptyFirstPartyTypeScriptSourceIsNotNamedAndLeavesTheModelComplete(t *testing.T) {
	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{Roots: []string{"."}}, unlistedResponse(".", nil), projectFiles(map[string]string{"lib/empty.ts": "", "lib/blank.ts": " \n\t\n"}))

	if len(model.Coverage.Diagnostics) != 0 {
		t.Errorf("diagnostics = %+v; want none", model.Coverage.Diagnostics)
	}
	if !model.Coverage.Complete {
		t.Errorf("complete = false; want true")
	}
}

// A source that cannot be read as TypeScript for a reason other than a syntax error or emptiness, such as binary
// content, is named as unavailable and makes the model incomplete.
func TestABinaryFirstPartyTypeScriptSourceIsNamedUnavailableAndMakesTheModelIncomplete(t *testing.T) {
	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{Roots: []string{"."}}, unlistedResponse(".", nil), projectFiles(map[string]string{"lib/binary.ts": "\x00\x01\x02 not text"}))

	got := diagnosticsOf(model.Coverage, DiagFileUnavailable)
	if len(got) != 1 || got[0].Path != "lib/binary.ts" {
		t.Fatalf("diagnostics = %+v; want one for lib/binary.ts", model.Coverage.Diagnostics)
	}
	if model.Coverage.Complete {
		t.Errorf("complete = true; want false")
	}
	if syntax := diagnosticsOf(model.Coverage, DiagFileSyntaxError); len(syntax) != 0 {
		t.Errorf("binary content is not a syntax error: %+v", syntax)
	}
}
