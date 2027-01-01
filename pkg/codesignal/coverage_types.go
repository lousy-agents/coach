package codesignal

// Coverage reports file-discovery accounting.
//
// TrackedFilesDiscovered, FilesAnalyzed and FilesUnanalyzable are full-repository accounting that only a Repository
// Baseline run (--baseline, with or without --worktree) measures. They are nil on a diff-flow report (--base,
// --worktree), where they are absent from the JSON instead of printed as a zero that was never measured; a measured
// zero is a non-nil pointer to zero and is printed. Report.Summary carries the diff flow's own file counts. A count is
// replaced, never changed through its pointer, so copies of a Coverage do not share one: use Counted to set one and
// Count to read one.
//
// A diff-flow Report still sets Coverage, to carry Excluded (the filtered-file tally, for the same "why did my file
// disappear" disclosure a baseline report gives) and Unsupported. Coverage is an object on every report.
type Coverage struct {
	TrackedFilesDiscovered *int            `json:"tracked_files_discovered,omitempty"`
	FilesAnalyzed          *int            `json:"files_analyzed,omitempty"`
	FilesUnanalyzable      *int            `json:"files_unanalyzable,omitempty"`
	Unsupported            []CoverageGroup `json:"unsupported"`
	Excluded               []CoverageGroup `json:"excluded"`
}

// CoverageReasonVendored is the Excluded group reason for a file under a dependency directory (Go under vendor,
// TypeScript and TSX under node_modules) that --scope production leaves out.
const CoverageReasonVendored = "vendored"

// Counted is a measured count, for a Coverage field.
func Counted(n int) *int { return &n }

// Count is the value of a Coverage count, and zero when it was not measured.
func Count(count *int) int {
	if count == nil {
		return 0
	}
	return *count
}

// MeasuredCoverage is a Coverage whose three counts are measured, all at zero, for a scan that accounts for every
// tracked file.
func MeasuredCoverage() Coverage {
	return Coverage{TrackedFilesDiscovered: Counted(0), FilesAnalyzed: Counted(0), FilesUnanalyzable: Counted(0)}
}

// WithTrackedChange is the coverage with its tracked-file count moved by delta.
func (c Coverage) WithTrackedChange(delta int) Coverage {
	c.TrackedFilesDiscovered = Counted(Count(c.TrackedFilesDiscovered) + delta)
	return c
}

// WithAnalyzedChange is the coverage with its analysed-file count moved by delta.
func (c Coverage) WithAnalyzedChange(delta int) Coverage {
	c.FilesAnalyzed = Counted(Count(c.FilesAnalyzed) + delta)
	return c
}

// WithUnanalyzableChange is the coverage with its unanalysable-file count moved by delta.
func (c Coverage) WithUnanalyzableChange(delta int) Coverage {
	c.FilesUnanalyzable = Counted(Count(c.FilesUnanalyzable) + delta)
	return c
}

// CoverageGroup summarizes a set of files sharing an exclusion/unsupported
// reason and language or file-type, rather than one entry per file.
type CoverageGroup struct {
	Reason   string `json:"reason"`
	Language string `json:"language,omitempty"`
	Count    int    `json:"count"`
}
