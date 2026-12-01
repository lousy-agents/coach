package semantics

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// What the upstream grammar rejects, checked against tree-sitter-typescript 0.23.2 (tsx) and gotreesitter v0.58.0, and
// accepted by tsc 7.0.2 in every row. The candidates are only the ampersands the grammar rejects: a shape it accepts is
// never rewritten. rejected holds the ordinals, among the ampersands of the source, of the ones that are candidates.
func TestRejectedAttributeAmpersandsAreExactlyTheShapesTheUpstreamGrammarRejects(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		rejected []int
	}{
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
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var want []int
			for ordinal, offset := range ampersandOffsets(c.source) {
				if containsInt(c.rejected, ordinal) {
					want = append(want, offset)
				}
			}
			got := rejectedAttributeAmpersands([]byte(c.source))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("rejected ampersands of %q = %v; want %v", c.source, got, want)
			}
		})
	}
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

func containsInt(values []int, want int) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// For every string of up to four of the symbols that matter, in either quote, the workaround finds a rejected ampersand
// exactly when the upstream grammar reports an error, and recovers a clean tree whenever it does. The grammar and the
// predicate cannot drift apart unnoticed.
func TestTheWorkaroundFiresExactlyWhenTheUpstreamGrammarRejectsTheString(t *testing.T) {
	var failures []string
	for _, content := range everyAttributeContent([]byte{'a', 'Z', '&', ';', '1', '#', 'x', ' ', 'f', 'g'}, 4) {
		for _, quote := range []string{`"`, `'`} {
			if message := checkAttributeString(quote + content + quote); message != "" && len(failures) < 10 {
				failures = append(failures, message)
			}
		}
	}
	if len(failures) > 0 {
		t.Errorf("the workaround and the upstream grammar disagree (GitHub issue #1082); the first:\n%s", strings.Join(failures, "\n"))
	}
}

// everyAttributeContent is every string of up to length of the symbols, the empty one included.
func everyAttributeContent(symbols []byte, length int) []string {
	contents := []string{""}
	last := []string{""}
	for range length {
		var next []string
		for _, prefix := range last {
			for _, symbol := range symbols {
				next = append(next, prefix+string(symbol))
			}
		}
		contents = append(contents, next...)
		last = next
	}
	return contents
}

func checkAttributeString(attribute string) string {
	source := []byte("export const A = () => <a href=" + attribute + ">x</a>;\n")
	parser := newSyntaxParser()
	tree, err := parser.parse(context.Background(), source, LanguageTSX)
	if err != nil {
		return err.Error()
	}
	rejected := tree.RootNode().HasError()
	tree.Close()
	candidates := len(rejectedAttributeAmpersands(source)) > 0
	if rejected != candidates {
		return attribute + ": the upstream grammar rejects it = " + strconv.FormatBool(rejected) + ", the workaround finds a candidate = " + strconv.FormatBool(candidates)
	}
	if !rejected {
		return ""
	}
	recovered, _ := reparseWithoutRejectedAmpersands(context.Background(), parser, source)
	if recovered == nil {
		return attribute + ": no clean tree was recovered"
	}
	recovered.Close()
	return ""
}
