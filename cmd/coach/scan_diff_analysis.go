package main

import (
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

func runDiffAnalysis(dir string, f codesignalFlags, stdin, stderr *os.File, ports scanPorts) (*codesignal.Report, error) {
	headSHA, mergeBaseSHA, err := gitrepo.ResolveRevisions(dir, f.base)
	if err != nil {
		return nil, err
	}

	selected, diagnostics, continuity, err := gitrepo.SelectChangedFiles(dir, mergeBaseSHA, headSHA)
	if err != nil {
		return nil, err
	}
	status := newScanStatus(dir, f)
	view := worktreeViewFor(status, f)
	project, typeScriptTestPatterns, diags, opErr := prepareScanProjectAnalysis(dir, headSHA, f, status, view, stdin, stderr, ports)
	if opErr != nil {
		// A source snapshot that cannot be read is reported ahead of the policy, as it was before the policy's patterns fed the scope.
		if _, err := scopeDiffSelection(dir, headSHA, f, view, scopedDiff{files: selected, diagnostics: diagnostics, continuity: continuity}, nil); err != nil {
			return nil, err
		}
		return nil, opErr
	}
	scoped, err := scopeDiffSelection(dir, headSHA, f, view, scopedDiff{files: selected, diagnostics: diagnostics, continuity: continuity}, typeScriptTestPatterns)
	if err != nil {
		return nil, err
	}
	diagnostics = append(scoped.diagnostics, committedWorkingTreeDisclosure(status, f)...)
	interrupt := newScanInterrupt()
	defer interrupt.Release()
	report, err := codesignalcli.AnalyzeChanges(interrupt.Context(), dir, headSHA, mergeBaseSHA, scoped.files, diagnostics, scoped.continuity, f.scope, scoped.excluded, project)
	interrupt.EndIfSignalled()
	if err != nil {
		return nil, wrapScanAnalysisError(err, dir, headSHA, f.namedPolicy, stderr)
	}
	report.Scope.BaseRef = f.base
	return withScopePolicy(withProjectDiagnostic(report, nil, diags...), project), nil
}
