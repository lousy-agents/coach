package configauthoring

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func aLayerWhosePrefixUniversalRootMatchesEvery(t *testing.T, discovered projectmodel.TSRootDiscoveryResult) {
	result, out := runAuthoringIn(t, coverageSourcesRepo(t), discovered,
		"1,2",
		"everything", ".",
		"",
		"",
		"",
		"approve",
	)

	if !result.Approved {
		t.Fatalf("expected Approved = true, got false; output:\n%s", out)
	}

	everythingLine := lineContaining(out, `layer "everything" (prefixes:`)
	if everythingLine == "" {
		t.Fatalf("expected a coverage line for layer everything, got:\n%s", out)
	}
	for _, file := range []string{"apps/api/a.ts", "apps/web/w.ts"} {
		if !strings.Contains(everythingLine, file) {
			t.Fatalf("expected the \".\" prefix to match every source under a selected root, missing %q, got:\n%s", file, everythingLine)
		}
	}
	if strings.Contains(everythingLine, "libs/shared/x.ts") {
		t.Fatalf("libs/shared is not a selected root, so the scan does not analyse its source and the preview must not list it, got:\n%s", everythingLine)
	}

	uncoveredLine := lineContaining(out, "no declared layer matches")
	if uncoveredLine == "" {
		t.Fatalf("expected an uncovered-directories line, got:\n%s", out)
	}
	if !strings.Contains(uncoveredLine, "(none)") {
		t.Fatalf("expected no discovered directory to be left uncovered when a layer's prefix is \".\", got:\n%s", uncoveredLine)
	}
}
