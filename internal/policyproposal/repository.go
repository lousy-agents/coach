package policyproposal

// Repository is what Init needs to know about, and may add to, the repository it onboards.
type Repository interface {
	// Revision is the commit the proposal is derived from.
	Revision() string
	// Policy is the policy file at a repository-relative path, on disk or at the revision. A file that fails the
	// policy schema is a UsageError, except at project.json, which other tools also use.
	Policy(path string) (ExistingPolicy, error)
	// SourceCounts counts the project's own source files at the revision.
	SourceCounts() (SourceCounts, error)
	// GoSources is the Go project at the revision.
	GoSources() (Sources, error)
	// TypeScriptSources is the TypeScript project at the revision, or what has to be in place before it can be read.
	TypeScriptSources() (Sources, error)
	// EntryExists is whether anything is at an --output path, on disk or at the revision. A path that cannot name a new file is a UsageError.
	EntryExists(path string) (bool, error)
	// CheckPolicy says why a scan would refuse a policy with this content, nil where it would read it.
	CheckPolicy(content []byte) error
	// Verify is what a scan of the revision finds with this policy held in memory as the file at path.
	Verify(language, path string, content []byte) (Verification, error)
	// Create writes a new policy file and never replaces an entry: one already there is a UsageError.
	Create(path string, content []byte) error
}

// ExistingPolicy is what a policy path holds.
type ExistingPolicy struct {
	Found  bool
	OnDisk bool
	// Language is the analysis the policy belongs to; a policy that names none is a Go policy.
	Language string
}

// Sources is one language's project that a proposal is derived from.
type Sources struct {
	Files []File
	// Roots are the directories a policy's roots name, empty where there is no project.
	Roots []string
	// Unread is what of the project could not be read, empty when the imports are all there.
	Unread []string
	// Unsupported is whether some of Unread is there because Coach cannot read it yet, so no edit and rerun supplies it.
	Unsupported bool
	// Unfollowed is the packages that a scan does not see imported by name.
	Unfollowed []UnfollowedPackage
	// Missing is what has to be in place before a TypeScript project can be read, nil when it was read.
	Missing *Prerequisite
}
