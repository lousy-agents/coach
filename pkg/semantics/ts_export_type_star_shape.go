package semantics

import "github.com/lousy-agents/coach/pkg/semantics/internal/engine"

// rejectedExportTypeKeyword is the ERROR node holding `type` when node is exactly `export`, ERROR{type}, `*` or a
// namespace_export, `from`, a string, and an optional semicolon, with comments allowed between them; otherwise nil.
//
// Rows flip the keyword's kind (`export foo * from`), its being alone (`export type type * from`), the number of parts
// (text after the module) and an error inside the module (an invalid escape). The grammar recovers no other input into
// an export_statement with a lone ERROR{type} in second place, so the clauses on the statement's kind, on `export`,
// `*`, `from`, a string, a final semicolon and an error inside the star are not reachable today. They stay because they
// are the shape #1198 names, so that a grammar update that recovers some other statement this way cannot widen the
// recovery without a failing row.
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
	return node.IsError() && node.ChildCount() == 1 && node.Child(0).Kind() == "type"
}
