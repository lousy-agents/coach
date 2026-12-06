package tstoolchain

import (
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// manifestReason is what the project's package.json told Coach when no TypeScript range is declared. The undeclared wording
// says only what is true: the file declares no TypeScript, cannot be read, or is absent.
type manifestReason struct {
	kind string
	// file is the repository path of the file that could not be read, when it is not the one at the repository root.
	file string
	// cause is why a compiler was refused, for the leaves-repository kind.
	cause string
}

var (
	manifestUndeclared          = manifestReason{}
	manifestUnreadable          = manifestReason{kind: "unreadable"}
	manifestInstalledUnreadable = manifestReason{kind: "installed-unreadable"}
	manifestAbsent              = manifestReason{kind: "absent"}
	manifestLeavesRepository    = manifestReason{kind: "refused-compiler"}
)

const (
	couldNotReadLead     = "Coach could not read "
	leavesRepositoryLead = "Coach does not follow a link out of the repository"
	tooManyFilesLead     = "the compiler under "
	exportsOutsideLead   = "Coach did not run the compiler, because "
)

func (r manifestReason) lead() string {
	switch r.kind {
	case manifestUnreadable.kind:
		return couldNotReadLead + r.fileOr("this project's package.json")
	case manifestInstalledUnreadable.kind:
		return couldNotReadLead + r.fileOr("node_modules/typescript/package.json")
	case manifestLeavesRepository.kind:
		return r.refusalLead()
	case manifestAbsent.kind:
		return "this project has no package.json"
	default:
		return "this project's package.json does not declare typescript"
	}
}

// refusalLead says why a compiler of the project's own was not run, naming what it is true of.
func (r manifestReason) refusalLead() string {
	file := r.fileOr("a root")
	switch r.cause {
	case projectreadiness.RefusalCauseTooManyFiles:
		return tooManyFilesLead + file + " holds more files than Coach checks"
	case projectreadiness.RefusalCauseUnreadable:
		return "Coach could not read " + file + ", which it checks before it runs the compiler"
	case projectreadiness.RefusalCauseExportsOutsidePackage:
		return exportsOutsideLead + file + " names a file outside its package"
	default:
		return leavesRepositoryLead + ", and " + file + " leads outside it"
	}
}

func (r manifestReason) fileOr(root string) string {
	if r.file == "" {
		return root
	}
	return escapedValue(r.file)
}

// manifestReasonOf reads the reason from the project facts the compiler aggregate carries.
func manifestReasonOf(aggregate compilerAggregate) manifestReason {
	switch {
	case aggregate.project.refusal.found():
		return manifestReason{kind: manifestLeavesRepository.kind, file: aggregate.project.refusal.path, cause: aggregate.project.refusal.cause}
	case aggregate.project.manifestUnreadable:
		return manifestReason{kind: manifestUnreadable.kind, file: aggregate.project.manifestFile}
	case aggregate.project.installedUnreadable:
		return manifestReason{kind: manifestInstalledUnreadable.kind, file: aggregate.project.installedFile}
	case !aggregate.project.hasManifest:
		return manifestAbsent
	default:
		return manifestUndeclared
	}
}

// unreadableFileOf is the repository path of name inside manifestDir, or "" when manifestDir is the repository root, whose
// files the wording names without a directory.
func unreadableFileOf(worktreeRoot, manifestDir, name string) string {
	relative, err := filepath.Rel(worktreeRoot, manifestDir)
	if err != nil || relative == "." {
		return ""
	}
	return filepath.ToSlash(filepath.Join(relative, name))
}
