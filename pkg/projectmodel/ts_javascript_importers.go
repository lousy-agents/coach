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
