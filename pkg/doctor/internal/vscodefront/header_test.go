package vscodefront_test

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/vscodefront"
)

func TestFindPlacesTheHeader(t *testing.T) {
	for _, row := range []struct {
		text         string
		found        bool
		header, rest string
		isClosed     bool
	}{
		{"---\na: b\n---\nbody\n", true, "a: b\n", "body\n", true},
		{"---\u00a0\t\na: b\n---  \r\nbody\n", true, "a: b\n", "body\n", true},
		{"---\ra: b\r---\rbody\r", true, "a: b\r", "body\r", true},
		{"---\na: b --- c\n---x\n ---\n---", true, "a: b --- c\n---x\n ---\n", "", true},
		{"---\n---\n---\n", true, "", "---\n", true},
		{"---\na: b\n", true, "a: b\n", "", false},
		{"---\n", true, "", "", false},
		{"---", true, "", "", false},
		{"----\na: b\n---\n", false, "", "", false},
		{"--\na: b\n---\n", false, "", "", false},
		{"\n---\na: b\n---\n", false, "", "", false},
		{"", false, "", "", false},
	} {
		header, found := vscodefront.Find([]byte(row.text), always)
		if found != row.found || header.IsClosed != row.isClosed {
			t.Errorf("%q: got a header %t, closed %t", row.text, found, header.IsClosed)
		} else if found && (row.text[header.Start:header.End] != row.header || row.text[header.Body:] != row.rest) {
			t.Errorf("%q: got header %q, rest %q", row.text, row.text[header.Start:header.End], row.text[header.Body:])
		}
	}
}
