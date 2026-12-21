package doctor

// Notice reports a path the run could not read, chose not to read, or cut off. It is never a finding.
type Notice struct {
	// Code names what happened. Each code has one fixed Incomplete value.
	Code NoticeCode `json:"code"`
	// Path is repo-relative, or the folder where the run stopped.
	Path string `json:"path"`
	// Incomplete is fixed per code: whether a notice of this code marks the run incomplete.
	Incomplete bool `json:"incomplete"`
	// Detail holds structured fields for the code. It never holds error text from the file system, the operating
	// system or the caller, which differs between machines, and never a symbolic link's text, which can name a host
	// path.
	Detail NoticeDetail `json:"detail,omitzero"`
}

// NoticeDetail holds a notice's structured fields. A field a code does not use is empty and left out of the JSON.
type NoticeDetail struct {
	Reason NoticeReason `json:"reason,omitempty"`
	// Limit names the limit that cut the run, by its field name in inputs.limits, on a limit-reached notice.
	Limit string `json:"limit,omitempty"`
	// Value is that limit's value.
	Value int64 `json:"value,omitempty"`
	// Count is how many entries a name-not-utf8 notice stands for.
	Count int `json:"count,omitempty"`
}

// NoticeCode names the kind of a notice. docs/doctor/spec.md lists each code with its fixed Incomplete value.
type NoticeCode string

const (
	// NoticeCancelled marks a run whose context ended. Reasons: canceled, deadline_exceeded, other.
	NoticeCancelled NoticeCode = "cancelled"
	// NoticeUnreadableDirectory marks a directory that could not be listed, whose listing was malformed (a name that
	// is not one path segment, a name twice, or a nil entry), or that lists a name that is not UTF-8 where a check
	// applies. Reasons: permission, not_exist, invalid, closed, other, non_utf8_name. An FS whose root listing fails
	// with fs.ErrInvalid is refused instead, but a malformed root listing gives invalid at ".".
	NoticeUnreadableDirectory NoticeCode = "unreadable-directory"
	// NoticeUnreadableFile marks an agent file that could not be opened, or whose path holds no regular file.
	// Reasons: permission, not_exist, invalid, closed, other, not_regular.
	NoticeUnreadableFile NoticeCode = "unreadable-file"
	// NoticeSymlinkOutsideRoot marks a symbolic link whose target is outside the tree. The run never reads the
	// target, and the notice does not mark the run incomplete. Reasons: absolute, above_root.
	NoticeSymlinkOutsideRoot NoticeCode = "symlink-outside-root"
	// NoticeSymlinkUnresolved marks a symbolic link the run could not follow where that leaves a check undecided: at
	// an agent file's path, at or above a catalog path or a harness's directory indicator, or at a subdirectory's own
	// .claude or .claude/rules, or anywhere for reasons other than not_exist and loop. Reasons: no_link_facts,
	// not_exist, loop, permission, invalid, closed, other, too_long, non_utf8_name.
	NoticeSymlinkUnresolved NoticeCode = "symlink-unresolved"
	// NoticeSymlinkDangling marks a symbolic link at any other path whose target is missing or loops. No check
	// applies there, so it does not mark the run incomplete. Reasons: not_exist, loop.
	NoticeSymlinkDangling NoticeCode = "symlink-dangling"
	// NoticeSymlinkCycle marks a symbolic link to a directory that holds it or to the root, or, inside a copy through
	// a link, to a folder the copy is already inside. The walk does not enter it; what a harness would load behind it
	// it also loads by a shorter path, so it does not mark the run incomplete.
	NoticeSymlinkCycle NoticeCode = "symlink-cycle"
	// NoticeSpecialFile marks a named pipe, socket, device or other irregular file, or a link to one, at a path no
	// check applies to. The run never opens it, and the notice does not mark the run incomplete. Reasons:
	// named_pipe, socket, device, irregular.
	NoticeSpecialFile NoticeCode = "special-file"
	// NoticeNameNotUTF8 marks a directory that lists files whose names are not valid UTF-8, at a path no check applies
	// to. The walk admits none of them, and the notice gives their count, never their bytes. It does not mark the run
	// incomplete.
	NoticeNameNotUTF8 NoticeCode = "name-not-utf8"
	// NoticeIgnoredAgentFile marks an agent file, or a folder at or above an agent location, that an ignore rule
	// skips. The run does not read it, on purpose, so the notice does not mark the run incomplete.
	NoticeIgnoredAgentFile NoticeCode = "ignored-agent-file"
	// NoticeIgnoreFileNotApplied marks a .gitignore the built-in matcher applies nothing from, as git does: reason
	// symlink for a symbolic link named .gitignore, which git 2.32 and later refuse to follow. Every clone of the
	// repository applies nothing from it too, so the notice does not mark the run incomplete.
	NoticeIgnoreFileNotApplied NoticeCode = "ignore-file-not-applied"
	// NoticeLimitReached marks where a limit cut the run off. Its detail names the limit and its value.
	NoticeLimitReached NoticeCode = "limit-reached"
	// NoticeCheckFailed marks a check that could not decide its result. Reason checks_not_implemented: the path is
	// an agent file and this version of the library has no check that reads it.
	NoticeCheckFailed NoticeCode = "check-failed"
)

// NoticeReason is a fixed, machine-readable reason, derived with errors.Is and never copied from an error's text.
type NoticeReason string

const (
	ReasonCanceled             NoticeReason = "canceled"
	ReasonDeadlineExceeded     NoticeReason = "deadline_exceeded"
	ReasonPermission           NoticeReason = "permission"
	ReasonNotExist             NoticeReason = "not_exist"
	ReasonInvalid              NoticeReason = "invalid"
	ReasonChecksNotImplemented NoticeReason = "checks_not_implemented"
	ReasonClosed               NoticeReason = "closed"
	ReasonOther                NoticeReason = "other"
	// ReasonNoLinkFacts: the FS does not implement fs.ReadLinkFS, so the run cannot tell where a link leads.
	ReasonNoLinkFacts NoticeReason = "no_link_facts"
	// ReasonLoop: following the link took more than 40 links, as a loop of links does.
	ReasonLoop NoticeReason = "loop"
	// ReasonAbsolute: the link's text is an absolute path, which the library never resolves; a relative link works
	// on every clone.
	ReasonAbsolute NoticeReason = "absolute"
	// ReasonAboveRoot: the link's text climbs above the root.
	ReasonAboveRoot NoticeReason = "above_root"
	// ReasonNotRegular: an agent file's path holds a named pipe, socket, device or other irregular file.
	ReasonNotRegular NoticeReason = "not_regular"
	ReasonNamedPipe  NoticeReason = "named_pipe"
	ReasonSocket     NoticeReason = "socket"
	ReasonDevice     NoticeReason = "device"
	ReasonIrregular  NoticeReason = "irregular"
	// ReasonNonUTF8Name: the directory lists a directory, or a name at an agent file's path, that is not valid UTF-8.
	ReasonNonUTF8Name NoticeReason = "non_utf8_name"
	// ReasonSymlink: the .gitignore is a symbolic link, which git does not follow.
	ReasonSymlink NoticeReason = "symlink"
	// ReasonTooLong: following the link would read more than 4096 bytes of link text, as Linux's PATH_MAX bounds.
	ReasonTooLong NoticeReason = "too_long"
)

// noticeMarksIncomplete fixes, per code, whether a notice marks the run incomplete (DR-8): only a notice that can
// leave a path some check applies to undecided does. A path no check applies to, or one deliberately not read,
// gets a code of its own that does not.
var noticeMarksIncomplete = map[NoticeCode]bool{
	NoticeCancelled:            true,
	NoticeUnreadableDirectory:  true,
	NoticeUnreadableFile:       true,
	NoticeSymlinkOutsideRoot:   false,
	NoticeSymlinkUnresolved:    true,
	NoticeSymlinkDangling:      false,
	NoticeSymlinkCycle:         false,
	NoticeSpecialFile:          false,
	NoticeNameNotUTF8:          false,
	NoticeIgnoredAgentFile:     false,
	NoticeIgnoreFileNotApplied: false,
	NoticeLimitReached:         true,
	NoticeCheckFailed:          true,
}

func newNotice(code NoticeCode, path string, detail NoticeDetail) Notice {
	return Notice{Code: code, Path: path, Incomplete: noticeMarksIncomplete[code], Detail: detail}
}

func reasonDetail(reason NoticeReason) NoticeDetail { return NoticeDetail{Reason: reason} }
