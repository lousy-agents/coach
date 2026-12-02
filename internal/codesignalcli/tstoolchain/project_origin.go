package tstoolchain

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

type projectRootOutcome struct {
	root         string
	candidate    string
	finding      string
	declaration  string
	manifestDir  string
	installed    bool
	disqualified bool
	unreadable   bool
	// manifestUnreadable and installedUnreadable say which file could not be read: the project's package.json, or the
	// installed TypeScript's node_modules/typescript/package.json. Both also set unreadable.
	manifestUnreadable  bool
	installedUnreadable bool
	unreadableFile      string
	// refusal is the part of a root, or of the compiler installed for it, that Coach does not run, when there is one: nothing
	// beyond it is read.
	refusal   containmentFinding
	ambiguous bool
}

type projectOriginContext struct {
	rootFindings             []projectreadiness.RootFinding
	someRootsResolvedNothing bool
	declarations             []rootDeclaration
	rejectedDeclaration      string
	// unreadable is whether a manifest or an installed package.json at a root could not be read; hasManifest is whether
	// any root has a package.json. The undeclared wording names the reason from these.
	unreadable          bool
	manifestUnreadable  bool
	installedUnreadable bool
	manifestFile        string
	installedFile       string
	refusal             containmentFinding
	refusals            []ProjectRefusal
	hasManifest         bool
}

type rootDeclaration struct {
	root     string
	declared string
}

func evaluateProjectOrigin(digests DigestSource, worktreeRoot string, roots []string) (originEvaluation, projectOriginContext) {
	if len(roots) == 0 {
		roots = []string{"."}
	}
	summary := projectRootSummary{
		projectOriginContext: projectOriginContext{rootFindings: make([]projectreadiness.RootFinding, 0, len(roots))},
	}
	for _, root := range roots {
		summary.absorb(resolveProjectRoot(worktreeRoot, root))
	}
	summary.close(len(roots))
	summary.compilerLabel = compilerPathIn(worktreeRoot, summary.installDir())
	ctx := summary.projectOriginContext
	ctx.unreadable = summary.unreadable
	ctx.manifestUnreadable = summary.manifestUnreadable
	ctx.installedUnreadable = summary.installedUnreadable
	ctx.manifestFile = summary.manifestFile
	ctx.installedFile = summary.installedFile
	ctx.refusal = summary.refusal
	ctx.refusals = summary.refusals
	ctx.hasManifest = summary.firstManifestDir != ""
	return summary.evaluation(digests), ctx
}

// refused is the outcome of a root whose files Coach does not run, because of the finding: it is unreadable, and names it.
func (outcome projectRootOutcome) refused(finding containmentFinding) projectRootOutcome {
	outcome.unreadable = true
	outcome.refusal = finding
	return outcome
}
