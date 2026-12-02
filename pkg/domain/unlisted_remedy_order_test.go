package domain

import (
	"strings"
	"testing"
)

// A remedy names the non-invasive route first, the policy's own file, and marks an edit to a build's file as the
// build's, which can change the build (#1150).

func TestTheGoWorkDuplicateRemedyMarksGoWorkAsTheBuildsFile(t *testing.T) {
	for _, code := range []string{"project_root_duplicate", "project_root_ambiguous"} {
		msg := DefaultDiagnosticMessage(code)
		if !strings.Contains(msg, "go.work is the Go build's file, so this edit can change the build") || !strings.Contains(msg, "The policy's roots must be normalized paths") {
			t.Errorf("%s: the remedy must mark go.work as the build's file and say why the policy cannot hold the duplicate: %q", code, msg)
		}
	}
}

func TestTheListedJavaScriptRemedyNarrowsRootsBeforeTheBuildEdit(t *testing.T) {
	msg := ListedJavaScriptRemedy
	narrow := strings.Index(msg, "narrow the policy's roots")
	build := strings.Index(msg, "Otherwise, stop your build's tsconfig from listing them")
	if narrow < 0 || build < 0 || narrow > build || strings.Contains(msg, "narrowing helps only where") || strings.Contains(msg, "belongs to the build") {
		t.Errorf("the listed-JavaScript remedy must narrow the policy's roots before the build's tsconfig.json: %q", msg)
	}
}
