package codesignal

import (
	"slices"
	"strings"
)

// requiredSideComplete reports whether one analyzed side's required coverage
// is complete: model must be "complete", and bypass must be "complete", "bounded" or
// "not_requested". A bounded search read everything and followed direct calls only, so it is no gap in what Coach was
// asked to read; a search cut short is "incomplete". Reachability is not part of required coverage.
func requiredSideComplete(model, bypass string) bool {
	return model == "complete" && (bypass == "complete" || bypass == ProvenanceBounded || bypass == "not_requested")
}

// RequiredCoverageIncomplete reports whether required project coverage is incomplete on the side the scan judges: the
// head of a --base diff, the working tree under --worktree, the revision under --baseline. The base side of a diff is
// reported in base_project_coverage and makes lifecycle unknown, but it does not decide this (GitHub issue #1092).
// Model or bypass incompleteness on the judged side counts; reachability incompleteness alone does not.
//
// A report with provenance (TypeScript) is judged by the head's model and bypass phases. A report without it, which is
// every schema-1 report and every Go report, is incomplete when a project_backend_unavailable diagnostic is present or
// its own completeness signals say so; see provenanceFreeCoverageIncomplete.
func RequiredCoverageIncomplete(report *Report) bool {
	if report == nil {
		return false
	}
	if hasWorktreeScanIncomplete(report.Scope, report.Diagnostics) || hasPolicyAbsentWithNoneRead(report.Scope, report.Diagnostics) {
		return true
	}
	if UnanalyzedSourceCount(report) > 0 {
		return true
	}
	if report.ProjectProvenance != nil {
		return !requiredProvenanceComplete(report.ProjectProvenance)
	}
	return hasProjectBackendUnavailable(report.Diagnostics) || provenanceFreeCoverageIncomplete(report)
}

// provenanceFreeCoverageIncomplete reads completeness from what a report without provenance does carry. Its
// project_coverage already folds the model and any required-layer bypass search of the head side into one complete flag.
// The base side of a diff is not in project_coverage, so an incomplete base side arrives as a
// project_lifecycle_indeterminate diagnostic that names only the base; it is a signal the text verdict uses to qualify
// an all-clear, and it does not decide the exit status.
func provenanceFreeCoverageIncomplete(report *Report) bool {
	if report.ProjectCoverage != nil && !report.ProjectCoverage.Complete {
		return true
	}
	return slices.ContainsFunc(report.Diagnostics, judgedSideIncompleteDiagnostic)
}

// judgedSideIncompleteDiagnostic is whether d says the judged side's coverage is incomplete: a project_coverage_incomplete
// diagnostic does, and so does a lifecycle diagnostic unless its only reasons are the base's.
func judgedSideIncompleteDiagnostic(d Diagnostic) bool {
	switch d.Kind {
	case DiagKindProjectCoverageIncomplete:
		return true
	case DiagKindProjectLifecycleIndeterminate:
		return !namesOnlyTheBase(d.Message)
	}
	return false
}

// namesOnlyTheBase is whether a lifecycle diagnostic's message gives base reasons and no head reason. The reason strings are the constants project_lifecycle_state.go writes into the message, which carries the only record of
// which side failed; a reason that is not recognised counts as the head's, so the gate fails closed.
func namesOnlyTheBase(message string) bool {
	base := strings.Contains(message, baseCoverageIncompleteReason) || strings.Contains(message, baseCoverageUnavailableReason)
	head := strings.Contains(message, headCoverageIncompleteReason) || strings.Contains(message, headCoverageUnavailableReason)
	return base && !head
}

// HasProjectCoverageDiagnostic reports whether diags carry a signal that
// project coverage was incomplete on either analyzed side. The text verdict uses it to qualify an all-clear for either
// side; the exit status reads the judged side only.
func HasProjectCoverageDiagnostic(diags []Diagnostic) bool {
	return slices.ContainsFunc(diags, func(d Diagnostic) bool {
		return d.Kind == DiagKindProjectCoverageIncomplete || d.Kind == DiagKindProjectLifecycleIndeterminate
	})
}

func requiredProvenanceComplete(prov *ProjectProvenance) bool {
	head := prov.Head.Coverage
	return requiredSideComplete(head.Model, head.Bypass) || bypassIncompleteOnlyForExemptCauses(head)
}

// bypassIncompleteOnlyForExemptCauses is whether the head's one incompleteness is a cause that does not fail the strict flag in
// this release: a complete model and a bypass phase that reads incomplete and is marked exempt.
func bypassIncompleteOnlyForExemptCauses(head ProvenanceCoverage) bool {
	return head.Model == "complete" && head.Bypass == "incomplete" && head.BypassStrictExempt
}

// StrictFlagSkippedUnreadHandlers is whether the report is incomplete only for causes the strict flag does not fail on in this
// release, so the text report tells the reader that the flag let it through.
func StrictFlagSkippedUnreadHandlers(report *Report) bool {
	if report == nil || report.ProjectProvenance == nil {
		return false
	}
	return bypassIncompleteOnlyForExemptCauses(report.ProjectProvenance.Head.Coverage) && !RequiredCoverageIncomplete(report)
}

func hasProjectBackendUnavailable(diags []Diagnostic) bool {
	return slices.ContainsFunc(diags, func(d Diagnostic) bool {
		return d.Kind == "project_backend_unavailable"
	})
}

// hasPolicyAbsentWithNoneRead reports whether the policy the revision selects is absent on disk and no other policy was
// read in its place, so the scan ran file-local and applied none of the rules the repository committed. A policy read
// from disk instead keeps the diagnostic but not the exit status. Unlike the worktree kinds it counts in a committed
// scan too.
func hasPolicyAbsentWithNoneRead(scope Scope, diags []Diagnostic) bool {
	return scope.Policy == nil && slices.ContainsFunc(diags, func(d Diagnostic) bool {
		return d.Kind == DiagKindProjectPolicyAbsentOnDisk
	})
}

// hasWorktreeScanIncomplete reports whether a --worktree scan recorded that
// part of the working tree could not be read, which makes the scan incomplete
// in every language. Four kinds say so: a skipped symbolic link, a changed
// path that nothing analyzed or accounted for, Git state the scan cannot see
// through (sparse checkout, skip-worktree, assume-unchanged, a dirty
// submodule or an untracked nested repository), and a failed status read. A
// scan-incomplete entry that says it hides no in-scope source does not count.
//
// Other diagnostics that qualify a --worktree verdict, such as
// continuity_not_determined, describe what the scan understood rather than what
// it could not read. They keep their place in the verdict text and leave the exit
// status alone, as they do in a committed scan. An unsupported_language path is
// source Coach should have read, and counts through UnanalyzedSourceCount, only
// when it is not documentation or configuration.
// Outside --worktree the same kinds describe a committed scan of a dirty tree
// and leave the exit status alone as well.
func hasWorktreeScanIncomplete(scope Scope, diags []Diagnostic) bool {
	if scope.Worktree == nil {
		return false
	}
	for _, d := range diags {
		switch d.Kind {
		case DiagKindWorktreeScanIncomplete:
			if d.QualifiesVerdict() {
				return true
			}
		case DiagKindWorktreeSymlinkSkipped, DiagKindWorktreeChangesNotAnalyzed, DiagKindWorktreeStatusCheckFailed:
			return true
		}
	}
	return false
}

// BaseProjectCoverageIncomplete reports whether the report's lifecycle diagnostic names the base side as incomplete or
// unavailable, which is the only place a report says so: the base's own coverage and causes are not carried.
func BaseProjectCoverageIncomplete(diags []Diagnostic) bool {
	return slices.ContainsFunc(diags, func(d Diagnostic) bool {
		return d.Kind == DiagKindProjectLifecycleIndeterminate &&
			(strings.Contains(d.Message, baseCoverageIncompleteReason) || strings.Contains(d.Message, baseCoverageUnavailableReason))
	})
}
