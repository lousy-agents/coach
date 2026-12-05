package projectmodel

import (
	"fmt"
	"strings"
)

// importedBySuffix says which analysed files import a JavaScript file, so a reader who sees tailwind.config.js named knows
// the TypeScript file that brought it in. A file the program holds without a relative import to it has no importer to name.
func importedBySuffix(importers []string) string {
	if len(importers) == 0 {
		return ""
	}
	shown := importers[:min(len(importers), namedJavaScriptFiles)]
	suffix := " (imported by " + strings.Join(shown, ", ")
	if more := len(importers) - len(shown); more > 0 {
		suffix += fmt.Sprintf(" and %d more", more)
	}
	return suffix + ")"
}

// importersOfKept keeps the importers of the JavaScript files that stayed in scope, so a file narrowed out names no importer.
func importersOfKept(importers map[string][]string, kept []string) map[string][]string {
	narrowed := map[string][]string{}
	for _, path := range kept {
		reachedBy, ok := importers[path]
		if !ok {
			continue
		}
		narrowed[path] = reachedBy
	}
	if len(narrowed) == 0 {
		return nil
	}
	return narrowed
}
