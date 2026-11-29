package codesignal

// RequiredCoverageDiagnostics are the report's diagnostics that make RequiredCoverageIncomplete true other than the
// causes that project coverage names itself: a working tree that could not be read, a policy that is absent on disk
// with none read in its place, and a project backend that was unavailable. A consumer that tells a person why the
// scan is incomplete, when the project coverage names no cause, reads them.
func RequiredCoverageDiagnostics(report *Report) []Diagnostic {
	if report == nil {
		return nil
	}
	worktree := hasWorktreeScanIncomplete(report.Scope, report.Diagnostics)
	policy := hasPolicyAbsentWithNoneRead(report.Scope, report.Diagnostics)
	var diagnostics []Diagnostic
	for _, d := range report.Diagnostics {
		if requiredCoverageDiagnostic(d, worktree, policy) {
			diagnostics = append(diagnostics, d)
		}
	}
	return diagnostics
}

func requiredCoverageDiagnostic(d Diagnostic, worktreeIncomplete, policyAbsent bool) bool {
	switch d.Kind {
	case DiagKindWorktreeScanIncomplete:
		return worktreeIncomplete && d.QualifiesVerdict()
	case DiagKindWorktreeSymlinkSkipped, DiagKindWorktreeChangesNotAnalyzed, DiagKindWorktreeStatusCheckFailed:
		return worktreeIncomplete
	case DiagKindProjectPolicyAbsentOnDisk:
		return policyAbsent
	}
	return d.Kind == "project_backend_unavailable"
}
