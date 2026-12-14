package sourcescope

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// vendoredDirectory is the dependency directory each language's own toolchain leaves out: the Go tool skips vendor,
// and tsc skips node_modules. A TypeScript file under vendor is first-party, as docs/cli-codesignal.md says.
func vendoredDirectory(language semantics.Language) string {
	switch language {
	case semantics.LanguageGo:
		return "vendor"
	case semantics.LanguageTypeScript, semantics.LanguageTSX:
		return "node_modules"
	default:
		return ""
	}
}

// isVendoredPath reports whether a repository-relative path has the language's dependency directory as a whole
// segment, case-sensitively, so a directory named vendors or my_vendor is not vendored.
func isVendoredPath(language semantics.Language, path string) bool {
	directory := vendoredDirectory(language)
	if directory == "" {
		return false
	}
	segments := strings.Split(path, "/")
	for _, segment := range segments[:len(segments)-1] {
		if segment == directory {
			return true
		}
	}
	return false
}
