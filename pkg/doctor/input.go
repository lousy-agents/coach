package doctor

import "io/fs"

// Input is everything a run reads. Equal inputs produce equal reports.
type Input struct {
	// FS is the repository root. It is required. Run refuses an FS that panics during the walk (as a nil pointer
	// stored in the interface usually does) or answers fs.ErrInvalid for "."; any other error listing a directory is
	// reported as an unreadable-directory notice. When FS implements fs.ReadLinkFS, the walk follows symbolic links
	// that stay inside the tree; otherwise each link it meets marks the run incomplete, except one whose name the spec
	// skips, which it never resolves. It reads link text literally: "/" is the only separator. osfs turns Windows link
	// text into this form; os.DirFS and os.Root.FS on Windows do not, so there a link whose text holds "\" or a drive
	// letter reports invalid, while text that uses only "/" resolves.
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
	// ListFiles asks for every admitted file in the report's facts.files. Without it, the report carries only the
	// agent files and how many files the walk admitted, because a list of every file in a large repository costs an
	// agent reading the report many tokens.
	ListFiles bool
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
	// MaxDepth is how many directories below the root the walk enters (10); the root is depth 0.
	MaxDepth int `json:"max_depth"`
	// MaxEntries is how many directory entries, of any kind, the walk examines (200,000), copies through links
	// included.
	MaxEntries int `json:"max_entries"`
	// MaxLinkCopies is how many folders, followed links and files the copies through links to folders reach (5,000).
	// A link to a folder of F files reached at L paths counts L×F. Hooks and other callers on a tight budget may lower
	// this and MaxEntries.
	MaxLinkCopies int `json:"max_link_copies"`
	// MaxFileBytes is the largest file, in bytes, the run reads (1,048,576). No check reads a file yet.
	MaxFileBytes int64 `json:"max_file_bytes"`
	// MaxEdges is how many imports and links the run follows (256). No check follows one yet.
	MaxEdges int `json:"max_edges"`
}
