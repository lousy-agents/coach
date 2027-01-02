package policyproposal

// Repository is what Init needs to know about, and may add to, the repository it onboards.
type Repository interface {
	// Revision is the commit the proposal is derived from.
	Revision() string
	// Policy is the policy file at a repository-relative path, on disk or at the revision. A file that fails the
	// policy schema is a UsageError, except at project.json, which other tools also use.
	Policy(path string) (ExistingPolicy, error)
	// GoSources is the Go project at the revision.
	GoSources() (Sources, error)
	// EntryExists is whether anything is at an --output path, on disk or at the revision. A path that cannot name a new file is a UsageError.
	EntryExists(path string) (bool, error)
	// CheckPolicy says why a scan would refuse a policy with this content, nil where it would read it.
	CheckPolicy(content []byte) error
	// Verify is what a scan of the revision finds with this policy held in memory as the file at path.
	Verify(path string, content []byte) (Verification, error)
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

// Sources is the Go project a proposal is derived from.
type Sources struct {
	Files []File
	// Roots are the Go module and workspace roots, empty where there is no Go module.
	Roots []string
	// HasTypeScript is whether the repository also holds TypeScript.
	HasTypeScript bool
	// Unread is what of the Go project could not be read, empty when the imports are all there.
	Unread []string
}
