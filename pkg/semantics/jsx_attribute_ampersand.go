package semantics

import (
	"context"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// The upstream tsx grammar (tree-sitter-typescript) rejects, inside a JSX attribute string, an ampersand that is
// followed by a letter and not completed by a semicolon, and one that ends the string, although tsc accepts both
// (GitHub issue #1082). The stock create-next-app page.tsx is one such file. gotreesitter reproduces the grammar, so
// bumping it does not help.
//
// A TSX file whose first parse has errors is parsed once more with each such ampersand replaced by a byte of the same
// width, and the new tree is used only when it has no errors and every replaced byte lies inside a JSX attribute
// string. The extractors read the tree's nodes against the original bytes, so no span, line, column or text ever shows
// the replacement. A file with a genuine syntax error keeps the first result.
//
// Remove this file, and the call in AnalyzeBytes, when tree-sitter-typescript accepts the input and gotreesitter has
// been updated to it. TestUpstreamStillRejectsAnAmpersandInAJSXAttributeString fails on that update to say so.

const attributeAmpersandPlaceholder = '_'

// reparseWithoutRejectedAmpersands returns the tree of content with the rejected ampersands of its JSX attribute
// strings replaced, and the offsets of the bytes replaced in it, or nil when that does not give a clean tree. The
// caller owns the tree and must Close it.
func reparseWithoutRejectedAmpersands(ctx context.Context, parser *syntaxParser, content []byte) (engine.Tree, []int) {
	candidates := rejectedAttributeAmpersands(content)
	if len(candidates) == 0 {
		return nil, nil
	}
	tree, inAttributes := cleanTreeWithPlaceholders(ctx, parser, content, candidates)
	if tree == nil || len(inAttributes) == 0 {
		closeTree(tree)
		return nil, nil
	}
	if len(inAttributes) == len(candidates) {
		return tree, candidates
	}
	// A candidate that is not in an attribute string, such as an ordinary string after an equals sign, is restored.
	tree.Close()
	tree, again := cleanTreeWithPlaceholders(ctx, parser, content, inAttributes)
	if tree == nil || len(again) != len(inAttributes) {
		closeTree(tree)
		return nil, nil
	}
	return tree, inAttributes
}

func closeTree(tree engine.Tree) {
	if tree != nil {
		tree.Close()
	}
}

// cleanTreeWithPlaceholders parses content with the candidates replaced and returns the tree when it has no error, with
// the candidates that lie inside a JSX attribute string.
func cleanTreeWithPlaceholders(ctx context.Context, parser *syntaxParser, content []byte, candidates []int) (engine.Tree, []int) {
	replaced := append([]byte(nil), content...)
	for _, offset := range candidates {
		replaced[offset] = attributeAmpersandPlaceholder
	}
	tree, err := parser.parse(ctx, replaced, LanguageTSX)
	if err != nil {
		return nil, nil
	}
	if tree.RootNode().HasError() {
		tree.Close()
		return nil, nil
	}
	var kept []int
	for _, offset := range candidates {
		if insideJSXAttributeString(tree.RootNode(), uint(offset)) {
			kept = append(kept, offset)
		}
	}
	return tree, kept
}

// insideJSXAttributeString is whether the byte at offset lies inside a string that is the value of a JSX attribute.
func insideJSXAttributeString(root engine.Node, offset uint) bool {
	node := root
	for node != nil {
		if node.Kind() == "string" && node.Parent() != nil && node.Parent().Kind() == "jsx_attribute" {
			return true
		}
		node = childContaining(node, offset)
	}
	return false
}

func childContaining(node engine.Node, offset uint) engine.Node {
	for i := 0; i < node.ChildCount(); i++ {
		if child := node.Child(i); child.StartByte() <= offset && offset < child.EndByte() {
			return child
		}
	}
	return nil
}
