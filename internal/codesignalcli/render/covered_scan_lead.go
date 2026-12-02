package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const defaultPolicyPath = ".lousy-agents/coach.json"

// renderCoveredAllClear is the verdict of a project scan that found nothing and analyzed every path. It says which project
// files a layer rule was applied to and which none was, so neither the layer-membership line nor a reach clause is needed
// beside it.
func renderCoveredAllClear(b *strings.Builder, report *codesignal.Report) {
	lead := coveredScanLead(report)
	bypass := bypassVerdictClause(report)
	if cause := policyVerdictClause(report); cause != "" {
		fmt.Fprintf(b, "%s, but %s.", lead, cause)
		if bypass != "" {
			fmt.Fprintf(b, " Separately, %s.", bypass)
		}
		b.WriteString("\n")
		return
	}
	if bypass != "" {
		lead += "; " + bypass
	}
	fmt.Fprintf(b, "%s.\n", lead)
}

// coveredAllClearApplies is whether the verdict is the covered all-clear: a project scan with next actions, no import that
// did not resolve, and no path that was not analyzed.
func coveredAllClearApplies(report *codesignal.Report) bool {
	return len(report.ProjectNextActions) > 0 &&
		len(unplacedImportClauses(report.Diagnostics)) == 0 &&
		report.Summary.FilesUnanalyzed == 0
}

// membershipLineIsInVerdict is whether the covered all-clear already says what the layer-membership line says, because the
// head is the only revision with files outside a layer.
func membershipLineIsInVerdict(report *codesignal.Report) bool {
	membership := report.LayerMembership
	return membership != nil && coveredAllClearApplies(report) && (membership.Base == nil || membership.Base.FilesOutsideLayers == 0)
}

func coveredScanLead(report *codesignal.Report) string {
	membership := report.LayerMembership
	if membership == nil {
		return "No layer findings in files inside declared layers"
	}
	head := membership.Head
	covered := head.AnalyzedFiles - head.FilesOutsideLayers
	switch {
	case covered == 0:
		return noFilesInLayersLead(report)
	case head.FilesOutsideLayers == 0:
		return allInsideLayersLead(covered)
	}
	return fmt.Sprintf("No layer findings. %d of %d project files are inside a declared layer; %s", covered, head.AnalyzedFiles, outsideLayersClause(membership))
}

// noFilesInLayersLead is the dead end of a policy whose layer paths name nothing under its roots: what no rule could check, and
// what to look at.
func noFilesInLayersLead(report *codesignal.Report) string {
	policy := defaultPolicyPath
	if report.Scope.Policy != nil && report.Scope.Policy.Path != "" {
		policy = report.Scope.Policy.Path
	}
	return "No project file is inside a declared layer, so " + notCheckedSubject(report.LayerMembership) + " files to check. Check that the layer paths in " + policy + " name directories under its roots, then rerun this scan"
}

func notCheckedSubject(membership *codesignal.LayerMembershipReport) string {
	if membership.ForbiddenImportsDeclared {
		return "forbidden_imports had no"
	}
	return "no layer rule had"
}

func allInsideLayersLead(files int) string {
	if files == 1 {
		return "No layer findings in the 1 project file; it is inside a declared layer"
	}
	return fmt.Sprintf("No layer findings in the %d project files; every one is inside a declared layer", files)
}

// outsideLayersClause names the files no layer rule was applied to: the first few, and how many more, when they are files
// and not the package directories a Go project is placed by.
func outsideLayersClause(membership *codesignal.LayerMembershipReport) string {
	head := membership.Head
	subject, pronoun, verb := "1 file", "it", "is"
	if head.FilesOutsideLayers > 1 {
		subject, pronoun, verb = fmt.Sprintf("%d files", head.FilesOutsideLayers), "them", "are"
	}
	if names := head.OutsideFilesNamed; len(names) > 0 && !membership.KeyedByPackageDirectory {
		subject += " (" + namedFiles(names, head.FilesOutsideLayers) + ")"
	}
	return fmt.Sprintf("%s %s outside every declared layer, so %s", subject, verb, notCheckedFor(membership, pronoun))
}

func namedFiles(names []string, total int) string {
	listed := strings.Join(names, ", ")
	if more := total - len(names); more > 0 {
		return fmt.Sprintf("%s and %d more", listed, more)
	}
	return listed
}

func notCheckedFor(membership *codesignal.LayerMembershipReport, pronoun string) string {
	if membership.ForbiddenImportsDeclared {
		return "forbidden_imports was not checked for imports to or from " + pronoun
	}
	return "no layer rule was applied to " + pronoun
}
