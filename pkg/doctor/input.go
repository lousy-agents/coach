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
	// Ignore controls git-ignore filtering. The zero value applies every .gitignore in the tree, as
	// git check-ignore --no-index does, and nothing from outside it.
	Ignore IgnoreInput
	// Limits bounds the walk. A zero field takes its default; a negative field is invalid.
	Limits Limits
	// Rules are the caller's own checks, run after the built-in ones in this order; their findings join the built-in
	// findings in the report's order. Their ids are namespaced outside "doctor/" (see Rule).
	Rules []Rule
	// Paths, when set, restricts the run to those repo-relative paths. This version refuses them.
	Paths []string
	// ListFiles asks for every admitted file in the report's facts.files. Without it, the report carries only the
	// agent files and how many files the walk admitted, because a list of every file in a large repository costs an
	// agent reading the report many tokens.
	ListFiles bool
}

// IgnoreInput controls which ignore rules apply. Nothing outside the tree counts unless the caller passes its bytes:
// nil content is not given, and any other slice, an empty one included, is. Disable with anything else, or a Matcher
// with exclude content, which only the built-in matcher reads, is refused with ErrInvalidInput. Ignored agent files,
// including local-only ones such as CLAUDE.local.md and .claude/settings.local.json, are reported with an
// ignored-agent-file notice and not checked; to have them checked, pass Disable, or a Matcher that admits them.
type IgnoreInput struct {
	// Disable turns git-ignore filtering off: no .gitignore is read and every file is admitted.
	Disable bool
	// Matcher replaces the built-in git-ignore matcher, which then reads no .gitignore.
	Matcher IgnoreMatcher
	// InfoExclude is the content of .git/info/exclude, when the caller wants it applied. It ranks below every
	// .gitignore in the tree and above GlobalExcludes, as in git.
	InfoExclude []byte
	// GlobalExcludes is the content of the file core.excludesFile names, when the caller wants it applied. It ranks
	// below everything else.
	GlobalExcludes []byte
}

// IgnoreMatcher decides whether a repo-relative, "/"-separated path is ignored. The walk asks it about every entry
// it examines, by the path a harness sees, which for a file reached through a link to a folder is a path through the
// link. It passes isDir true for a folder and false for anything else, a symbolic link to a folder included, as git
// does. Ignored must be pure: equal inputs give equal answers (DR-3). A Matcher that panics ends the run with
// ErrInvalidInput.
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
	// MaxFileBytes is the largest file, in bytes, the run reads (1,048,576): each .gitignore and each agent file. One
	// over the limit is not used and gets a limit-reached notice that marks the run incomplete. Reading and compiling
	// one file includes passes over the whole of it between which the run does not look at its context, about 5 ms for
	// each MiB, so raising this lets a run return that much later past its deadline.
	MaxFileBytes int64 `json:"max_file_bytes"`
	// MaxEdges is how many imports the run records in facts.edges (256).
	MaxEdges int `json:"max_edges"`
	// MaxIgnoreBytes is how many bytes of .gitignore files, in total, the built-in matcher compiles in one run
	// (4,194,304). Each real .gitignore counts once, however many paths links give it; one that applies nothing, and
	// InfoExclude and GlobalExcludes, count nothing, and so does every file when Disable or a Matcher is set. A
	// .gitignore's compiled rules are held for the whole run, at about 24 bytes of memory for each of its bytes, so
	// hooks on a tight budget may lower this. The .gitignore that would take the total past it is not applied, and the
	// walk stops there, as at MaxEntries, with a limit-reached notice that marks the run incomplete.
	MaxIgnoreBytes int64 `json:"max_ignore_bytes"`
	// MaxApplyToBytes is how many bytes facts.apply_to may hold (1,048,576), counted as encoding/json writes each
	// entry, compactly, in path order. Each entry costs about its path and values again in the report, links to one file
	// included, so hooks on a tight budget may lower this. The entry that would pass it and every one after it are
	// written with no values and left_out set, with one limit-reached notice that marks the run incomplete; the walk
	// and the checks go on (consensus panel round 11, Q22).
	MaxApplyToBytes int64 `json:"max_apply_to_bytes"`
	// MaxRelatedLocations is how many other paths at which Claude Code loads the same file one finding lists in
	// related_locations (16). They are ways that one file is reached, not other things to fix, so the rest are counted
	// in the finding's related_locations_left_out and the run stays complete. The report grows linearly with it
	// (consensus panel round 14, Q28). It caps a custom finding's related_locations the same way.
	MaxRelatedLocations int `json:"max_related_locations"`
	// MaxFindingsPerRule is how many findings one custom rule may add to the report (1,000). The rule's findings that
	// meet the contract are kept in the report's order up to it, and the rest are left out with one limit-reached
	// notice that names the rule and counts them, which marks the run incomplete. A
	// custom finding's RelatedLocations are also cut to MaxRelatedLocations, the rest counted in its
	// RelatedLocationsLeftOut.
	MaxFindingsPerRule int `json:"max_findings_per_rule"`
}
