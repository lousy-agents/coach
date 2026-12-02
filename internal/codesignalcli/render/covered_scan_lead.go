package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const coveredScanLeadNoFilesInLayers = "No project file is inside a declared layer, so no layer rule had files to check"

const coveredScanLeadWithoutCount = "No findings in files inside declared layers"

// renderCoveredAllClear is the verdict of a project scan that found nothing and analyzed every path. It says which project
// files were checked and which no layer rule was applied to, so the reach clause that other verdicts append is already in it.
func renderCoveredAllClear(b *strings.Builder, report *codesignal.Report) {
	lead := coveredScanLead(report)
	if cause := policyVerdictClause(report); cause != "" {
		fmt.Fprintf(b, "%s, but %s.\n", lead, cause)
		return
	}
	fmt.Fprintf(b, "%s.\n", lead)
}

func coveredScanLead(report *codesignal.Report) string {
	membership := report.LayerMembership
	if membership == nil {
		return coveredScanLeadWithoutCount
	}
	head := membership.Head
	covered := head.AnalyzedFiles - head.FilesOutsideLayers
	switch {
	case covered == 0:
		return coveredScanLeadNoFilesInLayers
	case head.FilesOutsideLayers == 0:
		return allInsideLayersLead(covered)
	}
	return fmt.Sprintf("No findings in %d of %d project files; %s", covered, head.AnalyzedFiles, outsideLayersClause(membership))
}

func allInsideLayersLead(files int) string {
	if files == 1 {
		return "No findings in the 1 project file; it is inside a declared layer"
	}
	return fmt.Sprintf("No findings in the %d project files; every one is inside a declared layer", files)
}

// outsideLayersClause names the files no layer rule was applied to when there are few enough to name and they are files,
// not the package directories a Go project is placed by.
func outsideLayersClause(membership *codesignal.LayerMembershipReport) string {
	head := membership.Head
	subject, pronoun, verb := "1 file", "it", "is"
	if head.FilesOutsideLayers > 1 {
		subject, pronoun, verb = fmt.Sprintf("%d files", head.FilesOutsideLayers), "them", "are"
	}
	if names := head.OutsideFilesNamed; len(names) > 0 && !membership.KeyedByPackageDirectory {
		subject += " (" + strings.Join(names, ", ") + ")"
	}
	return fmt.Sprintf("%s %s outside every declared layer, so no layer rule was applied to %s", subject, verb, pronoun)
}
