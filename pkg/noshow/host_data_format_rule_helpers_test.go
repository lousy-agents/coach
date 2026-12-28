package noshow_test

import (
	"go/ast"
	"slices"
)

// fmtFormatters are the fmt functions that write a value into a string or an error: an error's text, which os.DirFS
// fills with a host path, or a FileInfo printed whole, with its owner and local time.
var fmtFormatters = map[string]bool{
	"Sprint": true, "Sprintf": true, "Sprintln": true, "Errorf": true, "Append": true, "Appendf": true, "Appendln": true,
}

// specDecoderFiles are the library files that decode the spec data compiled into the binary, and nothing else, so
// their formatters may write any value they read: a name, a field or a decoding error (review round 3).
var specDecoderFiles = map[string]bool{
	"spec_catalog.go": true, "spec_catalog_location.go": true, "spec_check_methods.go": true, "spec_criteria.go": true,
	"spec_files.go": true, "spec_harnesses.go": true, "spec_requirements.go": true, "spec_strict_json.go": true,
	"spec_version.go": true, "spec_assumptions.go": true, "spec_walk.go": true, "spec_check_args.go": true, "spec_reference_args.go": true, "spec_frontmatter_args.go": true, "spec_json_keys.go": true,
	"spec_source.go": true, "spec_link_args.go": true,
}

// formatterUses reports, outside the spec decoders, each fmt formatter given a value the library did not make, and
// each formatter used as a value, which could be called with anything (review rounds 2 and 3, R2-M7). A value the
// library made is a constant or one of its package's sentinels that the function does not shadow; never recover()'s
// value, since Run's errors hold only constant reasons (consensus panel Q18b).
func formatterUses(source goSource, localNames map[string]string) []string {
	if specDecoderFiles[source.rel] {
		return nil
	}
	called := map[*ast.SelectorExpr]bool{}
	var uses []string
	for _, decl := range source.file.Decls {
		declUses, declCalled := formatterCalls(decl, localNames, source.sentinels)
		uses = append(uses, declUses...)
		uses = append(uses, decoderHelperCalls(decl, source.sentinels)...)
		for _, selector := range declCalled {
			called[selector] = true
		}
	}
	ast.Inspect(source.file, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok && isFormatter(selector, localNames) && !called[selector] {
			uses = append(uses, "uses fmt."+selector.Sel.Name+" as a value")
		}
		return true
	})
	return uses
}

// formatterCalls checks the formatter calls in one declaration, and returns the formatters it found called.
func formatterCalls(decl ast.Decl, localNames map[string]string, sentinels map[string]bool) ([]string, []*ast.SelectorExpr) {
	scope := declaredScope(decl, sentinels)
	var uses []string
	var called []*ast.SelectorExpr
	ast.Inspect(decl, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !isFormatter(selector, localNames) {
			return true
		}
		called = append(called, selector)
		if slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return !scope.made(arg) }) {
			uses = append(uses, "passes fmt."+selector.Sel.Name+" a value the library did not make")
		}
		return true
	})
	return uses, called
}

func isFormatter(selector *ast.SelectorExpr, localNames map[string]string) bool {
	return selectorPackage(selector, localNames) == "fmt" && fmtFormatters[selector.Sel.Name]
}
