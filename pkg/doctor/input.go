package doctor

import "io/fs"

// Input is everything a run reads. Equal inputs produce equal reports.
type Input struct {
	// FS is the repository root. It is required. Run refuses an FS that panics while listing its root (as a nil
	// pointer stored in the interface usually does) or answers fs.ErrInvalid for "."; any other error listing the
	// root is reported as an unreadable-directory notice.
	FS fs.FS
	// Ignore controls git-ignore filtering. The zero value is meant to apply the tree's own .gitignore files; this
	// version applies none and refuses any other value.
	Ignore IgnoreInput
	// Limits bounds the walk. A zero field takes its default; a negative field is invalid.
	Limits Limits
	// Rules are the caller's own checks. Their ids are namespaced outside "doctor/". This version refuses them.
	Rules []Rule
	// Paths, when set, restricts the run to those repo-relative paths. This version refuses them.
	Paths []string
}

// IgnoreInput controls which ignore rules apply. Nothing outside the tree counts unless the caller passes its bytes.
type IgnoreInput struct {
	// Disable turns git-ignore filtering off.
	Disable bool
	// Matcher replaces the built-in git-ignore matcher.
	Matcher IgnoreMatcher
	// InfoExclude is the content of .git/info/exclude, when the caller wants it applied.
	InfoExclude []byte
	// GlobalExcludes is the content of the file core.excludesFile names, when the caller wants it applied.
	GlobalExcludes []byte
}

// IgnoreMatcher decides whether a repo-relative, "/"-separated path is ignored.
type IgnoreMatcher interface {
	Ignored(path string, isDir bool) bool
}

// Limits bounds a run. A zero field takes its default from the spec data (pkg/doctor/spec/limits.json), shown after
// each field as it stands today; the report's inputs.limits states the limits applied.
type Limits struct {
	// MaxDepth is how many directories deep the walk descends (10).
	MaxDepth int `json:"max_depth"`
	// MaxEntries is how many files and directories the walk visits (200,000).
	MaxEntries int `json:"max_entries"`
	// MaxFileBytes is the largest file, in bytes, the run reads (1,048,576).
	MaxFileBytes int64 `json:"max_file_bytes"`
	// MaxEdges is how many imports and links the run follows (256).
	MaxEdges int `json:"max_edges"`
}
