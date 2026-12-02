package semantics

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// The workaround is a response to the upstream grammar rejecting valid TSX (GitHub issue #1082). This test fails when
// tree-sitter-typescript accepts the input and gotreesitter has been updated to it.
func TestUpstreamStillRejectsAnAmpersandInAJSXAttributeString(t *testing.T) {
	source := []byte("export const A = () => <a href=\"https://x.example/?a=1&b=2\">x</a>;\n")

	tree, err := newSyntaxParser().parse(context.Background(), source, LanguageTSX)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Close()

	if !tree.RootNode().HasError() {
		t.Fatalf("the upstream grammar now accepts an ampersand and a letter in a JSX attribute string: delete the workaround in jsx_attribute_ampersand.go and its call in parseSource, the rows that pin it, and its entry in the list of syntax recoveries in docs/cli-codesignal.md (GitHub issue #1082)")
	}
}

// A file that holds the rejected shape and also a genuine syntax error keeps the first parse's result: the workaround
// gives no tree, so the error is reported with the locations of the original bytes.
func TestAGenuineSyntaxErrorBesideTheRejectedShapeGivesNoRecoveredTree(t *testing.T) {
	cases := map[string]string{
		"an error the grammar recovers around":    "export default () => <a href=\"a&b\">{(}</a>;\n",
		"a statement with no initializer":         "function App() {\n  const x = ;\n  return <div title=\"a&b\" />;\n}\n",
		"an unclosed element":                     "export default () => <a href=\"a&b\">x;\n",
		"a rejected shape in a plain string only": "const q = \"a&b\";\nconst broken = (;\n",
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) { requireNoRecoveredTree(t, source) })
	}
}

func requireNoRecoveredTree(t *testing.T, source string) {
	t.Helper()
	tree, _ := reparseWithoutRejectedAmpersands(context.Background(), newSyntaxParser(), []byte(source))
	if tree != nil {
		tree.Close()
		t.Errorf("a recovered tree was returned for %q; the file has a genuine error", source)
	}
}

// A candidate that is not in a JSX attribute string, such as an ordinary string after an equals sign, is not rewritten,
// whether or not the file also holds a rejected attribute string.
func TestAnOrdinaryStringAfterAnEqualsSignIsNeverRewritten(t *testing.T) {
	source := "const q = \"a&b\";\nexport default () => <a href=\"c&d\">x</a>;\n"

	tree, replaced := reparseWithoutRejectedAmpersands(context.Background(), newSyntaxParser(), []byte(source))

	if tree == nil {
		t.Fatalf("the attribute string should be recovered while the ordinary string keeps its ampersand")
	}
	defer tree.Close()
	if want := []int{strings.Index(source, "&d")}; !reflect.DeepEqual(replaced, want) {
		t.Errorf("replaced bytes = %v; want only the one in the attribute string, %v", replaced, want)
	}
}

// Only an ampersand that sits inside a JSX attribute string of the recovered tree is a replaced byte.
func TestAReplacedByteInAnOrdinaryStringMakesNoRecoveredTree(t *testing.T) {
	source := []byte("const q = \"a&b\";\n")

	tree, _ := reparseWithoutRejectedAmpersands(context.Background(), newSyntaxParser(), source)

	if tree != nil {
		tree.Close()
		t.Errorf("a recovered tree was returned for a file with no JSX attribute string")
	}
}
