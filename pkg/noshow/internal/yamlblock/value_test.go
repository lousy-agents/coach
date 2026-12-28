package yamlblock_test

import (
	"testing"
)

const isNull, isText, isOther = "null", "text", "other"

// The types are what Bun 1.5.0 gives.
func TestValueTellsTextFromOtherPlainValues(t *testing.T) {
	for kind, values := range map[string][]string{
		isNull: {"~", "null", "Null", "NULL", ""},
		isOther: {"true", "True", "TRUE", "false", "False", "FALSE", "0", "9", "09", "10", "-1", "+1", "0o17", "0o0", "0o7", "-0o7", "0x1F",
			"0xaf09", "0xAF", "+0x1F", "1.5", "1.", ".5", "-.5", "+1.5", "1e5", "1E5", "1e+5", "1E-5", "1.5e3", "1.e3", ".inf", "-.inf",
			"+.Inf", ".INF", ".nan", ".NaN", ".NAN", "99999999999999999999"},
		isText: {"nULL", "tRUE", "yes", "off", "+", "+-1", "1a", "0o8", "0o", "-0o8", "0xg", "0xG", "0x", "0b1", ".", "1..5", "1.a", "a.1",
			"1e", "1E", "e5", "E5", "1eE5", "1Ee5", "1e5e5", ".e3", ".iNF", "-.nan", "1_000", "1:30", "2024-01-01", "é1", "1 2", "v1.2"},
	} {
		for _, text := range values {
			checkPlainValue(t, text, kind)
		}
	}
}

func checkPlainValue(t *testing.T, text, want string) {
	t.Helper()
	value, _ := parse(t, "x: "+text+"\n").Value("x")
	said, ok := value.Text()
	got := isOther
	switch {
	case value.IsNull():
		got = isNull
	case ok && said == text:
		got = isText
	}
	if got != want {
		t.Errorf("%q: got %s, want %s", text, got, want)
	}
	if quoted, _ := parse(t, "x: '"+text+"'\n").Value("x"); quoted.IsNull() {
		t.Errorf("'%s': got null", text)
	}
}

func TestValueSaysWhetherItIsAListWithItems(t *testing.T) {
	for _, row := range []struct {
		block             string
		isList, isNotNone bool
	}{
		{"x: []\n", true, false}, {"x: [a]\n", true, true}, {"x:\n- a\n", true, true}, {"x: a\n", false, false}, {"x: {a: b}\n", false, false}, {"y: &a [1]\nx: *a\n", true, true},
	} {
		value, _ := parse(t, row.block).Value("x")
		if value.IsList() != row.isList || value.HasItems() != row.isNotNone {
			t.Errorf("%q: got a list %t with items %t", row.block, value.IsList(), value.HasItems())
		}
	}
}

func TestValueTakesWhatHasTheTagOfTextForText(t *testing.T) {
	for _, block := range []string{"x: !!str 1\n", "x: !!str ~\n", "x: !!str true\n"} {
		value, _ := parse(t, block).Value("x")
		if text, ok := value.Text(); !ok || value.IsNull() || block != "x: !!str "+text+"\n" {
			t.Errorf("%q: got %q, text %t, null %t", block, text, ok, value.IsNull())
		}
	}
}

func TestValueSaysWhetherItIsTrue(t *testing.T) {
	for text, want := range map[string]bool{"true": true, "True": true, "TRUE": true, "tRUE": false, "false": false, "yes": false, "\"true\"": false, "[true]": false, "": false} {
		if value, _ := parse(t, "x: "+text+"\n").Value("x"); value.IsTrue() != want {
			t.Errorf("%q: got %t", text, !want)
		}
	}
}
