package tstoolchain

import "github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"

// containmentFinding is a part of a project's compiler that Coach does not run, and why. The zero value is none.
type containmentFinding struct {
	// path is where it is: a path in the repository for what is shown, or a path on disk while a walk is under way.
	path  string
	cause string
}

func (f containmentFinding) found() bool { return f.cause != "" }

func (f containmentFinding) at(path string) containmentFinding {
	return containmentFinding{path: path, cause: f.cause}
}

var (
	leavesRepository = containmentFinding{cause: projectreadiness.RefusalCauseLeavesRepository}
	tooManyFiles     = containmentFinding{cause: projectreadiness.RefusalCauseTooManyFiles}
	unreadablePart   = containmentFinding{cause: projectreadiness.RefusalCauseUnreadable}
	exportsOutside   = containmentFinding{cause: projectreadiness.RefusalCauseExportsOutsidePackage}
	notPublished     = containmentFinding{cause: projectreadiness.RefusalCauseNotPublishedPackage}
)
