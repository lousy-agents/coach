package semantics

import (
	"strings"
	"testing"
)

type referenceLimitCase struct {
	name      string
	attribute string
	rejected  bool
}

// The upstream tsx grammar accepts a character reference in a JSX attribute string only when its body has these lengths:
// 1 to 30 letters for a named one, 1 to 5 digits for a decimal one and 1 to 6 hex digits for a hexadecimal one. Each row
// is measured against tree-sitter-typescript 0.23.2 (tsx) through gotreesitter v0.58.0, just inside and just outside a
// limit; a row the grammar disagrees with fails on that, not on the workaround (GitHub issue #1082).
var referenceLimitCases = []referenceLimitCase{
	{"a named reference of one letter", `"a&a;b"`, false},
	{"a named reference of thirty letters", `"a&` + strings.Repeat("a", 30) + `;b"`, false},
	{"a named reference of thirty-one letters", `"a&` + strings.Repeat("a", 31) + `;b"`, true},
	{"a real named reference of thirty-one letters", `"a&CounterClockwiseContourIntegral;b"`, true},
	{"a named reference of thirty letters, single quotes", `'a&` + strings.Repeat("Z", 30) + `;b'`, false},
	{"a named reference of thirty-one letters, single quotes", `'a&` + strings.Repeat("Z", 31) + `;b'`, true},
	{"a decimal reference of one digit", `"a&#1;b"`, false},
	{"a decimal reference of five digits", `"a&#12345;b"`, false},
	{"a decimal reference of six digits", `"a&#123456;b"`, true},
	{"the largest code point in decimal, seven digits", `"a&#1114111;b"`, true},
	{"a hexadecimal reference of one digit", `"a&#x1;b"`, false},
	{"a hexadecimal reference of six digits", `"a&#x123456;b"`, false},
	{"a hexadecimal reference of seven digits", `"a&#x1234567;b"`, true},
	{"a hexadecimal reference of six digits with a capital X", `"a&#X12ABCD;b"`, false},
	{"a hexadecimal reference of seven digits with a capital X", `"a&#X12ABCDE;b"`, true},
	{"a hexadecimal reference with no digits", `"a&#x;b"`, true},
	{"a decimal reference with no digits", `"a&#;b"`, true},
}

func TestTheGrammarsReferenceLengthLimitsAreTheOnesThePredicateModels(t *testing.T) {
	for _, c := range referenceLimitCases {
		t.Run(c.name, c.check)
	}
}

func (c referenceLimitCase) check(t *testing.T) {
	if grammar := grammarRejects(t, c.attribute); grammar != c.rejected {
		t.Fatalf("the upstream grammar rejects %q = %v, but the row says %v: the row is wrong, not the workaround", c.attribute, grammar, c.rejected)
	}
	if message := checkAttributeString(c.attribute); message != "" {
		t.Errorf("%s", message)
	}
}

// For every attribute string built from a reference prefix, a run of one kind of byte of every length from 0 to 33, and
// an ending, the workaround finds a candidate exactly when the grammar rejects it, and recovers a clean tree whenever it
// does. The exhaustive test over short strings cannot reach a limit at 5, 6 or 30; this one is built around them.
func TestTheWorkaroundFiresExactlyAtTheReferenceLengthLimits(t *testing.T) {
	var failures []string
	for _, attribute := range referenceAttributesAroundTheLimits() {
		if message := checkAttributeString(attribute); message != "" && len(failures) < 10 {
			failures = append(failures, message)
		}
	}
	if len(failures) > 0 {
		t.Errorf("the workaround and the upstream grammar disagree at a length limit (GitHub issue #1082); the first:\n%s", strings.Join(failures, "\n"))
	}
}

func referenceAttributesAroundTheLimits() []string {
	var attributes []string
	for _, content := range referenceContentsAroundTheLimits() {
		attributes = append(attributes, `"`+content+`"`, `'`+content+`'`)
	}
	return attributes
}

// referenceContentsAroundTheLimits is every lead, an ampersand, a kind of reference, a run of one byte of every length
// from 0 to 33, and an ending.
func referenceContentsAroundTheLimits() []string {
	prefixes := joined(joined([]string{"", "a"}, []string{"&"}), []string{"", "#", "#x", "#X"})
	return joined(joined(prefixes, runsOfEveryLength([]string{"a", "Z", "1", "f", "g", " "}, 33)), []string{"", ";", "b", ";b", "&", " "})
}

func runsOfEveryLength(bytes []string, longest int) []string {
	var runs []string
	for _, b := range bytes {
		for length := 0; length <= longest; length++ {
			runs = append(runs, strings.Repeat(b, length))
		}
	}
	return runs
}

// joined is every string made of one of the first and one of the second.
func joined(first, second []string) []string {
	var all []string
	for _, a := range first {
		for _, b := range second {
			all = append(all, a+b)
		}
	}
	return all
}

func grammarRejects(t *testing.T, attribute string) bool {
	t.Helper()
	source := []byte("export const A = () => <a href=" + attribute + ">x</a>;\n")
	tree, err := newSyntaxParser().parse(t.Context(), source, LanguageTSX)
	if err != nil {
		t.Fatalf("parsing %q: %v", attribute, err)
	}
	defer tree.Close()
	return tree.RootNode().HasError()
}
