package semantics

import "github.com/lousy-agents/coach/pkg/semantics/internal/engine"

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
