package gitrepo

import (
	"strings"
	"testing"
)

// A name that does not resolve in a repository with all of its history is the scan's own message; in a shallow one,
// the missing history may be why, so the remedy is added to it. (#1029)
func TestAnUnresolvedBaseNameInAShallowCloneGetsTheShallowRemedy(t *testing.T) {
	source, _ := commitsAndSource(t)
	shallow := cloneOf(t, source, "--depth", "1")
	complete := cloneOf(t, source)

	_, _, shallowErr := ResolveRevisions(shallow, "origin/no-such-branch")
	_, _, completeErr := ResolveRevisions(complete, "origin/no-such-branch")

	for _, want := range []string{`--base "origin/no-such-branch" cannot be resolved to a commit`, "shallow clone", "fetch-depth", "--unshallow"} {
		if !strings.Contains(refusalText(shallowErr), want) {
			t.Errorf("shallow: %q does not contain %q", refusalText(shallowErr), want)
		}
	}
	if got := refusalText(completeErr); got != `coach codesignal: --base "origin/no-such-branch" cannot be resolved to a commit` {
		t.Errorf("complete: %q; want the message unchanged", got)
	}
}
