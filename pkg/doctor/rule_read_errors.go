package doctor

import "io/fs"

// readError is an error a rule's reader returns: constant text, so no FS error's text, which can name a host path,
// reaches a rule, and the kind of the FS error it stands for, for errors.Is.
type readError struct {
	text string
	kind error
}

func (e *readError) Error() string { return e.text }

func (e *readError) Is(target error) bool { return e.kind != nil && target == e.kind }

var (
	errNotAdmitted  = &readError{text: "doctor: the walk admitted no file at that path", kind: fs.ErrNotExist}
	errReaderClosed = &readError{text: "doctor: the rule's check has returned, so its reader is closed", kind: fs.ErrClosed}
	errReadTooLarge = &readError{text: "doctor: the file is larger than max_file_bytes"}
	// readErrors stands for each kind of FS error by its notice reason.
	readErrors = map[NoticeReason]*readError{
		ReasonPermission: {text: "doctor: the FS refused to read the file", kind: fs.ErrPermission},
		ReasonNotExist:   {text: "doctor: the file no longer exists", kind: fs.ErrNotExist},
		ReasonInvalid:    {text: "doctor: the FS called the read invalid", kind: fs.ErrInvalid},
		ReasonClosed:     {text: "doctor: the FS closed the file during the read", kind: fs.ErrClosed},
		ReasonOther:      {text: "doctor: the file could not be read"},
	}
)

// readErrorOf returns the constant error that stands for an FS error's kind.
func readErrorOf(err error) error {
	return readErrors[fileErrorReason(err)]
}
