package codesignalcli

import (
	"sort"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/pkg/semantics"
	. "github.com/onsi/gomega"
)

func isTypeScriptSource(path string) bool {
	return (strings.HasSuffix(path, ".ts") && !strings.HasSuffix(path, ".d.ts")) || strings.HasSuffix(path, ".tsx")
}

func sourceScopeProductionFiles(repo, head string, files map[string]string) []string {
	var selected []gitrepo.SelectedFile
	for path := range files {
		switch {
		case !isTypeScriptSource(path):
		case strings.HasSuffix(path, ".tsx"):
			selected = append(selected, gitrepo.SelectedFile{Path: path, Status: "modified", Language: semantics.LanguageTSX})
		default:
			selected = append(selected, gitrepo.SelectedFile{Path: path, Status: "modified", Language: semantics.LanguageTypeScript})
		}
	}
	classified, _, err := sourcescope.Apply(repo, head, "", "production", selected)
	Expect(err).NotTo(HaveOccurred())

	production := []string{}
	for _, file := range classified {
		if file.SourceScope == sourcescope.Production {
			production = append(production, file.Path)
		}
	}
	sort.Strings(production)
	return production
}
