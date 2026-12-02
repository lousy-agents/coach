package sourcescope

import (
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func classifySourceFile(file gitrepo.SelectedFile, goProduction map[string]bool, buildTarget string, configs tsConfigSet, hasTSConfig bool) string {
	if isUnderTestdata(file.Path) {
		return Excluded
	}
	switch file.Language {
	case semantics.LanguageGo:
		if goProduction[file.Path] {
			return Production
		}
		if strings.HasSuffix(file.Path, "_test.go") {
			return TestOnly
		}
		if buildTarget == "" {
			return Unknown
		}
		return Excluded
	case semantics.LanguageTypeScript, semantics.LanguageTSX:
		if isTypeScriptTestPath(file.Path) {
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
