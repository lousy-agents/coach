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

// rejectedAttributeAmpersands is the offsets of the ampersands the upstream grammar rejects in what looks like a JSX
// attribute string: a quoted string right after an equals sign. An ampersand that ends the string, or that is followed
// by letters that no semicolon completes, is rejected; a numeric or complete named entity, an ampersand followed by a
// space, a digit or another ampersand, and anything outside such a string are accepted, so they are not candidates.
func rejectedAttributeAmpersands(content []byte) []int {
	var offsets []int
	for i := 0; i < len(content); i++ {
		if content[i] != '=' {
			continue
		}
		open := skipSpaces(content, i+1)
		if open >= len(content) || (content[open] != '"' && content[open] != '\'') {
			continue
		}
		end := closingQuote(content, open)
		if end < 0 {
			break
		}
		offsets = append(offsets, rejectedAmpersandsIn(content, open+1, end)...)
		i = end
	}
	return offsets
}

func skipSpaces(content []byte, from int) int {
	for from < len(content) && (content[from] == ' ' || content[from] == '\t' || content[from] == '\n' || content[from] == '\r') {
		from++
	}
	return from
}

// closingQuote is the offset of the quote that closes the string opened at open, or -1 when the string is not closed.
func closingQuote(content []byte, open int) int {
	for j := open + 1; j < len(content); j++ {
		if content[j] == content[open] {
			return j
		}
	}
	return -1
}

func rejectedAmpersandsIn(content []byte, from, end int) []int {
	var offsets []int
	for k := from; k < end; k++ {
		if content[k] != '&' {
			continue
		}
		runEnd := runOf(content, k, end, func(b byte) bool { return b == '&' })
		if (runEnd-k)%2 == 1 && rejectedLoneAmpersand(content, runEnd, end) {
			offsets = append(offsets, runEnd-1)
		}
		k = runEnd - 1
	}
	return offsets
}

// rejectedLoneAmpersand is whether an ampersand that ends at after, in a string that ends at end, is one the upstream
// grammar rejects. Ampersands in a row pair off and are accepted; the one that is left over is rejected when it ends the
// string, when letters follow it that no semicolon completes, or when a hash follows it that no digits and semicolon
// complete.
func rejectedLoneAmpersand(content []byte, after, end int) bool {
	if after == end {
		return true
	}
	switch next := content[after]; {
	case isASCIILetter(next):
		return !endsWithSemicolon(content, runOf(content, after, end, isASCIILetter), end)
	case next == '#':
		return !validNumericReference(content, after+1, end)
	}
	return false
}

// validNumericReference is whether the bytes from digits, up to end, begin with the digits of a numeric character
// reference and its semicolon: decimal digits, or an x and hexadecimal digits.
func validNumericReference(content []byte, from, end int) bool {
	isDigits := isASCIIDigit
	if from < end && (content[from] == 'x' || content[from] == 'X') {
		from++
		isDigits = isASCIIHexDigit
	}
	digitsEnd := runOf(content, from, end, isDigits)
	return digitsEnd > from && endsWithSemicolon(content, digitsEnd, end)
}

func endsWithSemicolon(content []byte, at, end int) bool { return at < end && content[at] == ';' }

// runOf is the offset where the run of bytes satisfying in, starting at from, ends before end.
func runOf(content []byte, from, end int, in func(byte) bool) int {
	for from < end && in(content[from]) {
		from++
	}
	return from
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

func isASCIIHexDigit(b byte) bool {
	return isASCIIDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}
