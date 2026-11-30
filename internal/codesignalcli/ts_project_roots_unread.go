package codesignalcli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// tsNoProjectConfigCode is the code the sidecar gives a scan that opened no project because it was sent no tsconfig.json.
const tsNoProjectConfigCode = "ts_no_project_config"

// withUnreadableTSConfigJudged replaces the sidecar's cause when the roots held a tsconfig.json that the working tree could
// not read: the project opened none because the file was missing from the scan, so neither "no tsconfig.json was
// discovered" nor "hold no TypeScript project" is true. One project_roots_empty names the file and the cause, and coverage
// is incomplete, as for any other roots that analysed nothing.
func withUnreadableTSConfigJudged(coverage projectmodel.Coverage, roots []string, unreadable []UnreadableSource) projectmodel.Coverage {
	configs := unreadableUnder(unreadable, roots, isTSConfig)
	if len(configs) == 0 || projectmodel.SourceResolverConfigs(coverage.Counts) != 0 {
		return coverage
	}
	judged := coverage
	judged.Diagnostics = slices.DeleteFunc(slices.Clone(coverage.Diagnostics), func(diagnostic projectmodel.Diagnostic) bool {
		return diagnostic.Code == tsNoProjectConfigCode
	})
	return withRootsEmptyDiagnostic(judged, fmt.Sprintf("the policy's roots [%s] hold a tsconfig.json that could not be read: %s: tsconfig_count=%d, files_seen=%d; the TypeScript project analysis saw nothing",
		strings.Join(roots, ", "), unreadableList(configs), coverage.Counts["tsconfig_count"], coverage.Counts["files_seen"]))
}
