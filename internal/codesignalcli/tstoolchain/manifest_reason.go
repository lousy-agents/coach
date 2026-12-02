package tstoolchain

// manifestReason is what the project's package.json told Coach when no TypeScript range is declared. The undeclared wording
// says only what is true: the file declares no TypeScript, cannot be read, or is absent.
type manifestReason string

const (
	manifestUndeclared          manifestReason = ""
	manifestUnreadable          manifestReason = "unreadable"
	manifestInstalledUnreadable manifestReason = "installed-unreadable"
	manifestAbsent              manifestReason = "absent"
)

func (r manifestReason) lead() string {
	switch r {
	case manifestUnreadable:
		return "Coach could not read this project's package.json"
	case manifestInstalledUnreadable:
		return "Coach could not read node_modules/typescript/package.json"
	case manifestAbsent:
		return "this project has no package.json"
	default:
		return "this project's package.json does not declare typescript"
	}
}

// manifestReasonOf reads the reason from the project facts the compiler aggregate carries.
func manifestReasonOf(aggregate compilerAggregate) manifestReason {
	switch {
	case aggregate.project.manifestUnreadable:
		return manifestUnreadable
	case aggregate.project.installedUnreadable:
		return manifestInstalledUnreadable
	case !aggregate.project.hasManifest:
		return manifestAbsent
	default:
		return manifestUndeclared
	}
}
