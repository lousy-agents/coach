package semantics

import (
	"context"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// Analyzer runs the parse -> syntax-check -> extract pipeline against raw
// source bytes. It holds no C-backed resources between calls -- Parser,
// Tree, Query, and QueryCursor are all created fresh inside AnalyzeBytes --
// so a single *Analyzer is safe for concurrent use and has no Close method.
type Analyzer struct {
	maxFileBytes int
	languages    map[Language]bool // empty means "all supported"
}

// FileInput is one file to analyze. Path is opaque metadata: it is echoed
// into the returned Result verbatim (empty is allowed) but never opened.
type FileInput struct {
	Path     string
	Language Language
	Content  []byte
}

// AnalyzeBytes runs the full parse -> syntax-check -> extract pipeline
// against in.Content. On a clean parse it returns a Result with ParseStatus
// "ok" and a nil error. On a parse tree containing ERROR/MISSING nodes, it
// returns a partial Result (ParseStatus "syntax_errors", SyntaxErrors
// populated, Imports/Metrics/Findings zero-valued) alongside a non-nil error
// satisfying errors.Is(err, ErrSyntax). Any precondition failure (bad
// context, empty content, unsupported language, oversized content, binary
// content) or parse failure returns (nil, err).
func (a *Analyzer) AnalyzeBytes(ctx context.Context, in FileInput) (*Result, error) {
	if _, err := validate(ctx, in.Content, in.Language, a.maxFileBytes, a.languages); err != nil {
		return nil, err
	}

	tree, err := parseSource(ctx, in)
	if err != nil {
		return nil, err
	}
	defer tree.Close()

	root := tree.RootNode()
	if root.HasError() {
		issues := collectSyntaxIssues(root)
		result := &Result{
			Path:         in.Path,
			Language:     in.Language,
			ParseStatus:  ParseStatus("syntax_errors"),
			SyntaxErrors: issues,
		}
		return result, &SyntaxError{Issues: issues}
	}

	// AC-1.8 (mid-pipeline): re-check cancellation between parsing and
	// running import/feature extraction, since validate and parse only
	// check at their own entry points. Checked before the TS/TSX fallback
	// below too, since that walks the whole tree and shouldn't run once the
	// caller has already given up.
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// gotreesitter's TypeScript/TSX error recovery for a missing
	// right-hand-side expression (e.g. "const x = ;") discards the
	// malformed declaration entirely rather than emitting an ERROR/MISSING
	// node, so HasError() alone misses it (issue #33). This narrow,
	// TS/TSX-only fallback catches that specific shape when the grammar
	// itself reported a clean parse.
	if in.Language == LanguageTypeScript || in.Language == LanguageTSX {
		if issues := detectTSBareStatementTokens(root); len(issues) > 0 {
			result := &Result{
				Path:         in.Path,
				Language:     in.Language,
				ParseStatus:  ParseStatus("syntax_errors"),
				SyntaxErrors: issues,
			}
			return result, &SyntaxError{Issues: issues}
		}
	}

	// validate has already confirmed in.Language is registered, so this
	// lookup cannot miss.
	spec := languageRegistry[in.Language]
	imports, err := spec.extractImports(spec.engineLang, root, in.Content)
	if err != nil {
		return nil, err
	}
	metrics, findings := spec.computeFeatures(root, in.Content)

	var cognitive []FunctionCognitiveComplexity
	switch in.Language {
	case LanguageGo:
		cognitive = computeGoCognitiveComplexity(root, in.Content)
		metrics = applyCognitiveComplexityAggregates(metrics, cognitive, nil)
	case LanguageTypeScript, LanguageTSX:
		var topLevel []bool
		cognitive, topLevel = computeTSCognitiveComplexity(root, in.Content)
		metrics = applyCognitiveComplexityAggregates(metrics, cognitive, topLevel)
	}

	var reactComponents []ReactComponentFacts
	switch in.Language {
	case LanguageTypeScript, LanguageTSX:
		reactComponents = computeReactComponents(root, in.Content)
	}

	result := &Result{
		Path:                in.Path,
		Language:            in.Language,
		ParseStatus:         ParseStatus("ok"),
		Imports:             imports,
		Metrics:             metrics,
		Findings:            findings,
		CognitiveComplexity: cognitive,
		ReactComponents:     reactComponents,
	}
	return result, nil
}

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
