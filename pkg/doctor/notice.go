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
	// system or the caller, which differs between machines.
	Detail NoticeDetail `json:"detail,omitzero"`
}

// NoticeDetail holds a notice's structured fields. A field a code does not use is empty and left out of the JSON.
type NoticeDetail struct {
	Reason NoticeReason `json:"reason,omitempty"`
}

// NoticeCode names the kind of a notice.
type NoticeCode string

const (
	// NoticeCancelled marks a run whose context ended. Reasons: canceled, deadline_exceeded, other.
	NoticeCancelled NoticeCode = "cancelled"
	// NoticeUnreadableDirectory marks a directory that could not be listed. Reasons: permission, not_exist,
	// closed, other; invalid is reserved for directories below the root, because an FS that calls its root
	// invalid is refused.
	NoticeUnreadableDirectory NoticeCode = "unreadable-directory"
	// NoticeCheckFailed marks a check that could not decide its result. Reason checks_not_implemented: the tree
	// has entries and this version of the library has no check that reads them.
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
)
