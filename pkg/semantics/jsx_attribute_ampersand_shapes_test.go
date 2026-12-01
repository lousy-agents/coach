package semantics

import (
	"reflect"
	"testing"
)

type rejectedShapeCase struct {
	name     string
	source   string
	rejected []int
}

var rejectedShapeCases = []rejectedShapeCase{
	{"an ampersand and a letter, double quotes", `<a href="a&b">`, []int{0}},
	{"an ampersand and a letter, single quotes", `<a href='a&b'>`, []int{0}},
	{"an ampersand that starts the string", `<a href="&b">`, []int{0}},
	{"an ampersand and letters that a semicolon does not complete", `<a href="x?a=1&b=2">`, []int{0}},
	{"an ampersand that ends the string, double quotes", `<a href="a&">`, []int{0}},
	{"an ampersand that ends the string, single quotes", `<a href='a&'>`, []int{0}},
	{"an ampersand and a hash that digits and a semicolon do not complete", `<a href="a&#x;b">`, []int{0}},
	{"two rejected ampersands in one string", `<a href="a&b&c">`, []int{0, 1}},
	{"a rejected ampersand in each of two attributes", `<a href="a&b" id="c&d">`, []int{0, 1}},
	{"three ampersands in a row: the one left over", `<a href="a&&&b">`, []int{2}},
	{"spaces around the equals sign", `<a href = "a&b">`, []int{0}},
	{"a line break after the equals sign", "<a href=\n\"a&b\">", []int{0}},
	{"an equals sign and an ampersand inside the string, once", `<a title="a='&b'">`, []int{0}},
	{"a string that is never closed", `<a href="a&b`, nil},
	{"a named entity", `<a href="a&amp;b">`, nil},
	{"an unknown name completed by a semicolon", `<a href="a&foo;b">`, nil},
	{"a numeric entity", `<a href="a&#38;b">`, nil},
	{"a hexadecimal entity", `<a href="a&#x26;b">`, nil},
	{"an ampersand and a space", `<a href="a& b">`, nil},
	{"an ampersand and a digit", `<a href="a&1">`, nil},
	{"two ampersands", `<a href="a&&b">`, nil},
	{"two ampersands that end the string", `<a href="a&&">`, nil},
	{"an ampersand in an expression container", `<a href={"a&b"}>`, nil},
	{"an ampersand in JSX text", `<a>a&b</a>`, nil},
	{"an ampersand in code", `const x = a&b;`, nil},
	{"no ampersand", `<a href="ab">`, nil},
}

// What the upstream grammar rejects, checked against tree-sitter-typescript 0.23.2 (tsx) and gotreesitter v0.58.0, and
// accepted by tsc 7.0.2 in every row. The candidates are only the ampersands the grammar rejects: a shape it accepts is
// never rewritten. rejected holds the ordinals, among the ampersands of the source, of the ones that are candidates.
func TestRejectedAttributeAmpersandsAreExactlyTheShapesTheUpstreamGrammarRejects(t *testing.T) {
	for _, c := range rejectedShapeCases {
		t.Run(c.name, c.check)
	}
}

func (c rejectedShapeCase) check(t *testing.T) {
	want := ampersandsAtOrdinals(c.source, c.rejected)
	got := rejectedAttributeAmpersands([]byte(c.source))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rejected ampersands of %q = %v; want %v", c.source, got, want)
	}
}

// ampersandsAtOrdinals is the offsets of the ampersands of source at the given ordinals among its ampersands.
func ampersandsAtOrdinals(source string, ordinals []int) []int {
	var offsets []int
	for _, ordinal := range ordinals {
		offsets = append(offsets, ampersandOffsets(source)[ordinal])
	}
	return offsets
}

func ampersandOffsets(source string) []int {
	var offsets []int
	for i := 0; i < len(source); i++ {
		if source[i] == '&' {
			offsets = append(offsets, i)
		}
	}
	return offsets
}
