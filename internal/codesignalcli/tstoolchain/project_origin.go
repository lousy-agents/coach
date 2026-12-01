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
	ambiguous    bool
}

type projectOriginContext struct {
	rootFindings             []projectreadiness.RootFinding
	someRootsResolvedNothing bool
	declarations             []rootDeclaration
	rejectedDeclaration      string
	// unreadable is whether a manifest or an installed package.json at a root could not be read; hasManifest is whether
	// any root has a package.json. The undeclared wording names the reason from these.
	unreadable  bool
	hasManifest bool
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
	ctx.hasManifest = summary.firstManifestDir != ""
	return summary.evaluation(), ctx
}
