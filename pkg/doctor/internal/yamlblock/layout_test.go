package yamlblock_test

import (
	"errors"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// The tags are those of docs/doctor/frontmatter-readers.md: Claude Code 2.1.358 loaded a rule with each of the first as if the
// item were not there, and read nothing from a rule with one of the others.
func TestParseRefusesATagThatStartsWithAMark(t *testing.T) {
	for _, tag := range []string{"!", "!a", "!Z", "!0", "!9", "!-", "!!str"} {
		if _, err := yamlblock.Parse([]byte("x:\n- a\n- "+tag+" b\n"), func() bool { return true }); err != nil {
			t.Errorf("%s: got %v", tag, err)
		}
	}
	for _, mark := range "$&'()*+./:;=?@_~" {
		if _, err := yamlblock.Parse([]byte("x:\n- a\n- !"+string(mark)+"b/**\n"), func() bool { return true }); !errors.Is(err, yamlblock.ErrSyntax) {
			t.Errorf("!%c: got %v", mark, err)
		}
	}
}
