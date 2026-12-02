package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func renderCoverageSection(b *strings.Builder, coverage *codesignal.Coverage) {
	if coverage == nil || (len(coverage.Unsupported) == 0 && len(coverage.Excluded) == 0) {
		return
	}

	b.WriteString("\nCoverage:\n")
	for _, g := range coverage.Unsupported {
		fmt.Fprintf(b, "  unsupported: %d %s files\n", g.Count, terminalText(g.Language))
	}
	for _, g := range coverage.Excluded {
		fmt.Fprintf(b, "  excluded: %d %s %s files\n", g.Count, g.Reason, terminalText(g.Language))
	}
}

func writeSortedIntMap(b *strings.Builder, label string, values map[string]int) {
	if len(values) == 0 {
		return
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(b, "  %s: %s=%d\n", label, key, values[key])
	}
}

func renderProjectCoverageSection(b *strings.Builder, coverage *projectmodel.Coverage) {
	if coverage == nil {
		return
	}

	fmt.Fprintf(b, "\nProject coverage: phase=%s, complete=%t\n", coverage.Phase, coverage.Complete)
	writeSortedIntMap(b, "count", coverage.Counts)
	writeSortedIntMap(b, "budget", coverage.Budgets)
	for _, group := range groupProjectDiagnostics(coverage.Diagnostics) {
		fmt.Fprintf(b, "  project diagnostic: %s: %s%s\n", group.code, terminalLines(group.message, "\n    "), occurrenceSuffix(group.count))
	}
}

type projectDiagnosticGroup struct {
	code, message string
	count         int
}

// groupProjectDiagnostics keys on code and message together so two different
// messages under one code both stay visible; only identical entries merge.
func groupProjectDiagnostics(diagnostics []domain.Diagnostic) []projectDiagnosticGroup {
	type key struct{ code, message string }
	indexByKey := make(map[key]int, len(diagnostics))
	var groups []projectDiagnosticGroup
	for _, diagnostic := range diagnostics {
		k := key{diagnostic.Code, diagnostic.Message}
		if i, seen := indexByKey[k]; seen {
			groups[i].count++
			continue
		}
		indexByKey[k] = len(groups)
		groups = append(groups, projectDiagnosticGroup{code: diagnostic.Code, message: diagnostic.Message, count: 1})
	}
	return groups
}

func occurrenceSuffix(count int) string {
	if count == 1 {
		return ""
	}
	return fmt.Sprintf(" (%d occurrences)", count)
}
