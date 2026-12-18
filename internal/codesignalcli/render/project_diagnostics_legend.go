package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const topDiagnosticCodes = 3

func renderProjectDiagnosticsLegend(b *strings.Builder, report *codesignal.Report) {
	if projectDiagnosticsClause(report) == "" {
		return
	}
	b.WriteString("project diagnostics: notes the project model recorded while building (e.g. unresolved imports, skipped files, limits); grouped by code under Project coverage below")
	counts := map[string]int{}
	var codes []string
	for _, d := range report.ProjectCoverage.Diagnostics {
		if counts[d.Code] == 0 {
			codes = append(codes, d.Code)
		}
		counts[d.Code]++
	}
	sort.SliceStable(codes, func(i, j int) bool { return counts[codes[i]] > counts[codes[j]] })
	codes = codes[:min(topDiagnosticCodes, len(codes))]
	for i, code := range codes {
		sep := ", "
		if i == 0 {
			sep = ": "
		}
		fmt.Fprintf(b, "%s%s %d", sep, code, counts[code])
	}
	b.WriteString("\n")
}
