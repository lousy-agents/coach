package semantics

import (
	"context"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// The upstream TypeScript and TSX grammars (tree-sitter-typescript) accept `export type` only before an export clause,
// so they reject `export type * from 'm'` and `export type * as ns from 'm'`, which TypeScript 5.0 added and tsc
// accepts (GitHub issue #1198). Prisma's prisma-client generator writes both. gotreesitter pins the grammar's latest
// commit, so bumping it does not help.
//
// The grammar recovers each such statement as an export_statement whose ERROR child holds only the `type` keyword. A
// file whose first parse has errors is parsed once more with those keywords written as spaces, and the new tree is used
// only when it has no errors. The extractors read the tree's nodes against the original bytes, so no span, line, column
// or text shows the substitution. The statement's type-only meaning is not carried by this tree: pkg/semantics extracts
// no re-export, and the project analysis reads the file with the TypeScript compiler, which sees the original bytes.
//
// Remove this file, and its call in parseSource, when tree-sitter-typescript accepts the syntax and gotreesitter has
// been updated to it. TestUpstreamStillRejectsExportTypeStar fails on that update to say so.

// withoutRejectedExportTypeKeywords returns content with the `type` keyword of each rejected `export type *` statement
// in root written as spaces, or nil when root holds none.
func withoutRejectedExportTypeKeywords(root engine.Node, content []byte) []byte {
	keywords := rejectedExportTypeKeywords(root, nil)
	if len(keywords) == 0 {
		return nil
	}
	blanked := append([]byte(nil), content...)
	for _, keyword := range keywords {
		for offset := keyword.StartByte(); offset < keyword.EndByte(); offset++ {
			blanked[offset] = ' '
		}
	}
	return blanked
}

// reparseClean parses content and returns the tree only when it has no error. The caller owns the tree and must Close
// it.
func reparseClean(ctx context.Context, parser *syntaxParser, content []byte, language Language) engine.Tree {
	tree, err := parser.parse(ctx, content, language)
	if err != nil {
		return nil
	}
	if tree.RootNode().HasError() {
		tree.Close()
		return nil
	}
	return tree
}

func rejectedExportTypeKeywords(node engine.Node, found []engine.Node) []engine.Node {
	if !node.HasError() {
		return found
	}
	if keyword := rejectedExportTypeKeyword(node); keyword != nil {
		return append(found, keyword)
	}
	for i := 0; i < node.ChildCount(); i++ {
		found = rejectedExportTypeKeywords(node.Child(i), found)
	}
	return found
}

// rejectedExportTypeKeyword is the ERROR node holding `type` when node is exactly `export`, ERROR{type}, `*` or a
// namespace_export, `from`, a string, and an optional semicolon, with comments allowed between them; otherwise nil.
func rejectedExportTypeKeyword(node engine.Node) engine.Node {
	if node.Kind() != "export_statement" {
		return nil
	}
	var parts []engine.Node
	for i := 0; i < node.ChildCount(); i++ {
		if child := node.Child(i); child.Kind() != "comment" {
			parts = append(parts, child)
		}
	}
	if len(parts) == 6 && parts[5].Kind() == ";" {
		parts = parts[:5]
	}
	if len(parts) != 5 {
		return nil
	}
	export, keyword, star, from, module := parts[0], parts[1], parts[2], parts[3], parts[4]
	if export.Kind() != "export" || !isLoneTypeKeyword(keyword) || from.Kind() != "from" || module.Kind() != "string" {
		return nil
	}
	if star.Kind() != "*" && star.Kind() != "namespace_export" {
		return nil
	}
	if star.HasError() || module.HasError() {
		return nil
	}
	return keyword
}

func isLoneTypeKeyword(node engine.Node) bool {
	if !node.IsError() || node.ChildCount() != 1 {
		return false
	}
	keyword := node.Child(0)
	return keyword.Kind() == "type" && keyword.StartByte() == node.StartByte() && keyword.EndByte() == node.EndByte()
}
