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

// ErrOutOfScope is what a FileReader returns in a scoped run (Input.Paths) for a file that Input.Paths does not name. It is an
// fs.ErrNotExist for errors.Is, but says nothing about whether the file is there. A FileLocal rule that needs the file
// should return it, wrapped or not: the run then says with a scope-undecided notice that only a full run can decide the
// rule, and stays complete. As with any other error, none of the findings that Check returns beside it is kept. Return it
// alone: joined with another error, by errors.Join say, it hides that one, and the run is complete all the same. A rule that
// gets it and returns no error leaves no trace of it in the report. For a file that the run was given and did not admit, such
// as one that git ignores, the reader returns the same error as in a full run.
var ErrOutOfScope error = &readError{text: "doctor: a scoped run reads only the files that Input.Paths names", kind: fs.ErrNotExist}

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
