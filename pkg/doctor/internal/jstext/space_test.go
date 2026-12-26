package jstext_test

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// The white space of ECMAScript's \s and of trim.
const space = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

func TestIsSpace(t *testing.T) {
	for _, r := range space {
		if !jstext.IsSpace(r) {
			t.Errorf("%U: got no space", r)
		}
	}
	for _, r := range "a0\x00\x08\x0e\x1f\x7f\u0085\u009f\u00a1\u167f\u1681\u180e\u1fff\u200b\u2027\u202a\u202e\u2030\u205e\u2060\u2fff\u3001\ufefe\uff00\ufffd" {
		if jstext.IsSpace(r) {
			t.Errorf("%U: got space", r)
		}
	}
}

func TestTrimAndSpaceEnd(t *testing.T) {
	if got := string(jstext.Trim([]byte(space + "a" + space + "b" + space))); got != "a"+space+"b" {
		t.Errorf("Trim: got %q", got)
	}
	for text, want := range map[string]int{"": 0, "a": 0, " \u00a0a ": 3, space: len(space), "\xff": 0} {
		if got := jstext.SpaceEnd([]byte(text), 0); got != want {
			t.Errorf("SpaceEnd of %q: got %d, want %d", text, got, want)
		}
	}
	if got := jstext.SpaceEnd([]byte("a  b"), 1); got != 3 {
		t.Errorf("SpaceEnd from 1: got %d", got)
	}
}

func TestLengthCountsAsJavaScriptDoes(t *testing.T) {
	for text, want := range map[string]int{"": 0, "ab": 2, "é\u2028": 2, "\uffff": 1, "\U00010000": 2, "😀a": 3, "\xff\xe2": 2} {
		if got := jstext.Length([]byte(text)); got != want {
			t.Errorf("%q: got %d, want %d", text, got, want)
		}
	}
}
