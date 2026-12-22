package doctor_test

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// shiftsColumnsAfterBOM counts a leading BOM's three bytes in the columns of every range on line 1 of a file that
// starts with one, as a doctor that measured columns before dropping the BOM would (audit item 11, AC-6.1).
func shiftsColumnsAfterBOM(dir string) string {
	report := runListing(doctor.Input{FS: osfsAt(dir)})
	startsWithBOM := func(name string) bool {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		return err == nil && strings.HasPrefix(string(data), "\ufeff")
	}
	for i, edge := range report.Facts.Edges {
		report.Facts.Edges[i].Range = shiftedLineOne(edge.Range, startsWithBOM(edge.From))
	}
	for i, finding := range report.Findings {
		if finding.Range != nil {
			shifted := shiftedLineOne(*finding.Range, startsWithBOM(finding.Path))
			report.Findings[i].Range = &shifted
		}
	}
	return marshalled(report)
}

func shiftedLineOne(r doctor.Range, bom bool) doctor.Range {
	if bom && r.StartLine == 1 {
		r.StartColumn += 3
		r.EndColumn += 3
	}
	return r
}
