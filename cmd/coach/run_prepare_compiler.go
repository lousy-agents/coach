package main

import (
	"fmt"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectcheck"
	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
)

const prepareCompilerMiseUsagePrefix = "coach codesignal --baseline --prepare-compiler --project-language typescript"

// runPrepareCompilerMiseTypeScript dispatches `coach codesignal --baseline
// --prepare-compiler --project-language typescript`'s consented mise
// compiler-setup flow. The interactivity check on stdin runs before any
// revision resolution or readiness computation: with no controlling terminal
// -- or with one nobody is attending, which nonInteractiveRequested is what
// detects -- this never prompts and never mutates mise state.
func runPrepareCompilerMiseTypeScript(dir string, f codesignalFlags, stdin, stdout, stderr *os.File) int {
	if reason := interactiveRefusalReason(f, stdin); reason != "" {
		fmt.Fprintf(stderr, "%s: %s; refusing to enter interactive compiler setup or mutate mise state.\n", prepareCompilerMiseUsagePrefix, reason)
		return 2
	}
	return prepareCompilerMiseTypeScript(productionCompilerSources(), dir, stdin, stdout, stderr, f.namedPolicy)
}

// prepareCompilerMiseTypeScript writes its entire interactive transcript
// (choice list, preview, and every prompt) to stderr, never stdout: this
// flow never produces a report of its own. stdout is accepted as a
// parameter only for signature symmetry with the rest of this package's CLI
// dispatch functions and is otherwise unused.
func prepareCompilerMiseTypeScript(sources tstoolchain.CompilerSources, dir string, stdin, stdout, stderr *os.File, policy policyref.Ref) int {
	revision, err := gitrepo.ResolveBaselineRevision(dir)
	if err != nil {
		fmt.Fprintf(stderr, "%s: could not resolve the baseline revision: %s\n", prepareCompilerMiseUsagePrefix, err)
		return 3
	}

	readiness, err := projectcheck.RunWith(sources, dir, revision, policy)
	if err != nil {
		err = wordBlobReadFailure(gitrepo.RunBytes, dir, err, "")
		fmt.Fprintf(stderr, "%s: could not compute project readiness: %s\n", prepareCompilerMiseUsagePrefix, err)
		return 3
	}

	ctx, stop := interruptibleContext()
	defer stop()
	result := tssetup.RunPrepareCompilerMiseSetup(sources, ctx, dir, revision, policy, &readiness, stdin, stderr)
	return reportPrepareCompilerMiseResult(result, revision, judgedPolicyPath(dir, revision, policy), stderr)
}

// judgedPolicyPath is the path whose policy readiness judged, so that a restore it offers names the file to restore. A
// path discovery cannot name leaves the policy's own path, which is empty for a discovered policy.
func judgedPolicyPath(dir, revision string, policy policyref.Ref) string {
	path, err := projectcheck.JudgedPolicyPath(dir, revision, policy)
	if err != nil {
		return policy.Path
	}
	return path
}
