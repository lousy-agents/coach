package tstoolchain

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAValueIsCutOnlyPastTheLimitAndAtARuneBoundary(t *testing.T) {
	atLimit := strings.Repeat("a", maxShownValueRunes)
	multibyte := strings.Repeat("é", maxShownValueRunes+5)

	if got := shownValue(atLimit); got != atLimit {
		t.Errorf("a value of exactly %d runes is cut to %d bytes, want it whole", maxShownValueRunes, len(got))
	}
	if got := shownValue(atLimit + "b"); got != atLimit+"…" {
		t.Errorf("a value one rune over the limit = %q, want the limit and an ellipsis", got)
	}
	got := shownValue(multibyte)
	if !utf8.ValidString(got) || utf8.RuneCountInString(got) != maxShownValueRunes+1 {
		t.Errorf("a multibyte value was cut to %d runes (valid %v), want %d and valid", utf8.RuneCountInString(got), utf8.ValidString(got), maxShownValueRunes+1)
	}
	if got := shownValue(""); got != "" {
		t.Errorf("shownValue(\"\") = %q, want it empty", got)
	}
}
