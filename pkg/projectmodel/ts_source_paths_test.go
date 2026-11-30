package projectmodel

import (
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

// A test file under a dot directory is not counted as seen, as the sidecar leaves such a source out of the unlisted set.
func TestATestFileUnderADotDirectoryIsNotCountedAsSeen(t *testing.T) {
	files := []projectbridge.ProjectFile{{Path: "src/a.test.ts"}, {Path: ".gen/g.test.ts"}, {Path: "src/.cache/c.test.ts"}}
	rules := sourceScope{testOnly: isTestFile}
	raw := []RootScope{{Root: ".", UnlistedPaths: []string{"src/a.test.ts"}}}

	seen, unlisted := testSourceCounts(raw, files, rules)

	if seen != 1 || unlisted != 1 {
		t.Errorf("seen %d, unlisted %d; want 1 and 1", seen, unlisted)
	}
}
