// Package projectcheck runs `coach codesignal --check-project`: it evaluates
// the committed policy, project shape, host runtime, compiler, package
// manager, and dirty worktree, then aggregates them into one readiness result
// with ordered gaps and next actions.
package projectcheck

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/pkgmanager"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// Run evaluates the project at revision, resolving the compiler through sources. The policy is judged from the working
// tree: the file the user named, or the one discovery finds there. A caller
// holding a discovered policy may pass it as it is.
func Run(sources tstoolchain.CompilerSources, dir, revision string, policy policyref.Ref) (*projectreadiness.Result, error) {
	result, err := RunWith(sources, dir, revision, policy)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// RunWith is Run that returns the result by value, as evaluate does. The setup that installs a compiler rechecks readiness
// through the sources it installed with, so the recheck looks where the install put the compiler and accepts what it accepted.
func RunWith(sources tstoolchain.CompilerSources, dir, revision string, policy policyref.Ref) (projectreadiness.Result, error) {
	return runBy(readinessGit(), sources, dir, revision, policy)
}

// runBy is RunWith with the git that answers the questions about the policy given by the caller.
func runBy(run gitrepo.Runner, sources tstoolchain.CompilerSources, dir, revision string, policy policyref.Ref) (projectreadiness.Result, error) {
	judgment, err := judgePolicy(run, dir, revision, policy)
	if err != nil {
		return projectreadiness.Result{}, err
	}
	return evaluate(run, sources, dir, revision, judgment)
}

// evaluate is Run for a policy already judged.
func evaluate(run gitrepo.Runner, sources tstoolchain.CompilerSources, dir, revision string, judgment policyJudgment) (projectreadiness.Result, error) {
	policyPath, policyCheck, roots := judgment.path, judgment.check, judgment.roots
	projectShape, err := checkProjectShape(run, dir, revision, roots, policyCheck.State == projectreadiness.Pass)
	if err != nil {
		return projectreadiness.Result{}, err
	}
	runtime := tstoolchain.CheckNode(tstoolchain.WorktreeRoot(dir))
	node := tstoolchain.NodeCompatibilityMirror(runtime)
	compiler := tstoolchain.ResolveCompiler(sources, dir, roots)
	packageManager := pkgmanager.Check(dir, roots, policyCheck.State == projectreadiness.Pass)

	checks := projectreadiness.Checks{
		ProjectShape:   projectShape,
		Policy:         policyCheck,
		Node:           node,
		Runtime:        runtime,
		Compiler:       compiler,
		PackageManager: packageManager,
	}

	dirtyRoots, err := dirtyRelevanceRoots(run, dir, revision, judgment)
	if err != nil {
		return projectreadiness.Result{}, err
	}
	dirty, err := detectRelevantDirtyWorktree(dir, dirtyRoots, policyPath)
	if err != nil {
		return projectreadiness.Result{}, err
	}

	miseChoices := tstoolchain.EvaluateMiseSetupChoices(sources, dir, roots)
	status, gaps, nextActions, warnings := aggregateReadiness(checks, dirty.RelevantChanges, miseChoices)
	warnings = append(warnings, judgment.warnings...)

	return projectreadiness.Result{
		SchemaVersion: projectreadiness.SchemaVersion,
		Status:        status,
		Language:      "typescript",
		Revision:      revision,
		DirtyWorktree: dirty,
		Checks:        checks,
		Gaps:          gaps,
		Warnings:      warnings,
		NextActions:   nextActions,
		MiseChoices:   miseChoices,
	}, nil
}
