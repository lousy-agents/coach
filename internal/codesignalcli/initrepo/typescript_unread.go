package initrepo

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// unreadTypeScript is what an incomplete model left out, in the words a scan gives, which name the file and the fix.
func unreadTypeScript(coverage projectmodel.Coverage) (gaps []string, unsupported bool) {
	if coverage.Complete {
		return nil, false
	}
	for _, diagnostic := range coverage.Diagnostics {
		gaps = append(gaps, typeScriptGap(diagnostic))
	}
	unsupported = slices.ContainsFunc(coverage.Diagnostics, notReadableYet)
	if len(gaps) > namedGaps {
		gaps = append(gaps[:namedGaps], fmt.Sprintf("and %d more", len(gaps)-namedGaps))
	}
	if len(gaps) == 0 {
		return []string{"project analysis coverage is incomplete"}, false
	}
	return gaps, unsupported
}

func typeScriptGap(diagnostic projectmodel.Diagnostic) string {
	message := strings.TrimSuffix(diagnostic.Message, ".")
	if message == "" {
		message = diagnostic.Code
	}
	if diagnostic.Path == "" || strings.Contains(message, diagnostic.Path) {
		return message + "."
	}
	return diagnostic.Path + ": " + message + "."
}

// notReadableYet is whether a cause can stay however the repository is edited: an analyzer that did not run, a
// configuration that an npm package supplies, or a baseUrl import of a file coach does not read.
func notReadableYet(diagnostic projectmodel.Diagnostic) bool {
	return diagnostic.Code == projectmodel.DiagBackendUnavailable || diagnostic.Code == baseURLUnresolvedCode || strings.Contains(diagnostic.Message, unsupportedWording)
}

const (
	unsupportedWording    = "not yet supported"
	baseURLUnresolvedCode = "ts_base_url_unresolved_import"
)
