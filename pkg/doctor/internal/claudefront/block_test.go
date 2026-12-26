package claudefront_test

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
)

func TestFindPlacesTheBlock(t *testing.T) {
	for _, row := range []struct {
		text  string
		found bool
		block string
		rest  string
	}{
		{"---\na: b\n---\nbody\n", true, "a: b\n", "body\n"},
		{"--- \t\n\n a: b\n---\nbody\n", true, " a: b\n", "body\n"},
		{"---\na: b --- c\nd\n", true, "a: b ", "c\nd\n"},
		{"---\n---\n\n body\n", true, "", "body\n"},
		{"---\na: b\n----\nbody\n", true, "a: b\n", "-\nbody\n"},
		{"---x\na: b\n---\n", false, "", ""},
		{"--- ---\na: b\n", false, "", ""},
		{"\n---\na: b\n---\n", false, "", ""},
		{"x---\na: b\n---\n", false, "", ""},
		{"abc\na: b\n---\n", false, "", ""},
		{"---\na: b\n--\n", false, "", ""},
		{"---", false, "", ""},
		{"", false, "", ""},
	} {
		block, found := claudefront.Find([]byte(row.text))
		if found != row.found {
			t.Errorf("%q: got %t", row.text, found)
		} else if found && (row.text[block.Start:block.End] != row.block || row.text[block.Body:] != row.rest) {
			t.Errorf("%q: got block %q, rest %q", row.text, row.text[block.Start:block.End], row.text[block.Body:])
		}
	}
}
