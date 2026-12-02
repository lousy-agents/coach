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
	// leavesRepository is the repository path of the link that leads outside the repository, when a root or the compiler
	// installed for it does: it is refused, and nothing beyond the link is read.
	leavesRepository string
	ambiguous        bool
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
	leavesRepository    string
	refusals            []ProjectRefusal
	hasManifest         bool
}

type rootDeclaration struct {
	root     string
	declared string
}

func evaluateProjectOrigin(worktreeRoot string, roots []string) (originEvaluation, projectOriginContext) {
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
	ctx := summary.projectOriginContext
	ctx.unreadable = summary.unreadable
	ctx.manifestUnreadable = summary.manifestUnreadable
	ctx.installedUnreadable = summary.installedUnreadable
	ctx.manifestFile = summary.manifestFile
	ctx.installedFile = summary.installedFile
	ctx.leavesRepository = summary.leavesRepository
	ctx.refusals = summary.refusals
	ctx.hasManifest = summary.firstManifestDir != ""
	return summary.evaluation(), ctx
}

// refused is the outcome of a root whose files cannot be read because a link on the way to them leads outside the
// repository: it is unreadable, and names the link.
func (outcome projectRootOutcome) refused(link string) projectRootOutcome {
	outcome.unreadable = true
	outcome.leavesRepository = link
	return outcome
}
