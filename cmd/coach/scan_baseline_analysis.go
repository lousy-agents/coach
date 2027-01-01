package main

import (
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

func runBaselineAnalysis(dir string, f codesignalFlags, stdin, stderr *os.File, ports scanPorts) (*codesignal.Report, error) {
	revisionSHA, err := gitrepo.ResolveBaselineRevision(dir)
	if err != nil {
		return nil, err
	}
	discovered, coverage, err := gitrepo.DiscoverTrackedFiles(dir, revisionSHA)
	if err != nil {
		return nil, err
	}
	status := newScanStatus(dir, f)
	view := worktreeViewFor(status, f)
	project, typeScriptTestPatterns, diags, opErr := prepareScanProjectAnalysis(dir, revisionSHA, f, status, view, stdin, stderr, ports)
	if opErr != nil {
		// A source snapshot that cannot be read is reported ahead of the policy, as it was before the policy's patterns fed the scope.
		if _, err := scopeBaselineSelection(dir, revisionSHA, f, view, discovered, coverage, nil); err != nil {
			return nil, err
		}
		return nil, opErr
	}
	scoped, err := scopeBaselineSelection(dir, revisionSHA, f, view, discovered, coverage, typeScriptTestPatterns)
	if err != nil {
		return nil, err
	}
	disclosure := committedWorkingTreeDisclosure(status, f)
	interrupt := newScanInterrupt()
	defer interrupt.Release()
	report, err := codesignalcli.AnalyzeBaseline(interrupt.Context(), dir, revisionSHA, scoped.files, disclosure, f.scope, scoped.coverage, project)
	interrupt.EndIfSignalled()
	if err != nil {
		return nil, wrapScanAnalysisError(err, dir, revisionSHA, f.namedPolicy, stderr)
	}
	return withScopePolicy(withProjectDiagnostic(report, nil, diags...), project), nil
}
