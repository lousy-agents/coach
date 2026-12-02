package semantics

import (
	"context"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// parseSource parses in.Content. A TypeScript or TSX file whose first parse has errors is parsed again with the syntax
// recoveries for valid input the upstream grammar rejects, and gets that tree when it is clean: the `type` keyword of
// `export type *` (GitHub issue #1198) and, in TSX, the ampersands of JSX attribute strings (GitHub issue #1082).
func parseSource(ctx context.Context, in FileInput) (engine.Tree, error) {
	parser := newSyntaxParser()
	tree, err := parser.parse(ctx, in.Content, in.Language)
	if err != nil || (in.Language != LanguageTypeScript && in.Language != LanguageTSX) || !tree.RootNode().HasError() {
		return tree, err
	}
	content := in.Content
	if blanked := withoutRejectedExportTypeKeywords(tree.RootNode(), in.Content); blanked != nil {
		if recovered := reparseClean(ctx, parser, blanked, in.Language); recovered != nil {
			tree.Close()
			return recovered, nil
		}
		content = blanked
	}
	if in.Language != LanguageTSX {
		return tree, nil
	}
	if recovered, _ := reparseWithoutRejectedAmpersands(ctx, parser, content); recovered != nil {
		tree.Close()
		return recovered, nil
	}
	return tree, nil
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
