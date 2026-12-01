package configauthoring

import (
	"errors"
	"testing"
)

func TestPathIndexStateNeverCallsAnUnreadableIndexUntracked(t *testing.T) {
	unreadable := func(string, ...string) ([]byte, error) {
		return nil, errors.New("the index could not be read")
	}

	if got := pathIndexState(unreadable, t.TempDir(), ".lousy-agents/coach.json"); got != IndexUnknown {
		t.Fatalf("pathIndexState over an unreadable index = %v, want IndexUnknown (never IndexUntracked)", got)
	}
}

func TestPathIndexStateReportsAPathTheIndexHoldsNoEntryFor(t *testing.T) {
	empty := func(string, ...string) ([]byte, error) {
		return nil, nil
	}

	if got := pathIndexState(empty, t.TempDir(), ".lousy-agents/coach.json"); got != IndexUntracked {
		t.Fatalf("pathIndexState over an empty index listing = %v, want IndexUntracked", got)
	}
}
