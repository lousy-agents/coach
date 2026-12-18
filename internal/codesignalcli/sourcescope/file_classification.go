package sourcescope

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func classifySourceFile(file gitrepo.SelectedFile, goProduction map[string]bool, buildTarget string, configs tsConfigSet, hasTSConfig bool, typeScriptTestPatterns []string) string {
	if isVendoredPath(file.Language, file.Path) {
		return Vendored
	}
	switch file.Language {
	case semantics.LanguageGo:
		if goProduction[file.Path] {
			return Production
		}
		if isGoTestOnlyPath(file.Path) {
			return TestOnly
		}
		if buildTarget == "" {
			return Unknown
		}
		return Excluded
	case semantics.LanguageTypeScript, semantics.LanguageTSX:
		if isTypeScriptTest(file.Path, typeScriptTestPatterns) {
			return TestOnly
		}
		if hasTSConfig && configs.selects(file.Path) {
			return Production
		}
		return Unknown
	default:
		return Unknown
	}
}
