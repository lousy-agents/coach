package doctor

import (
	"errors"
	"fmt"
	"io/fs"
)

// rootNotice lists the tree's root. No check reads the tree yet, so a root with any entry, or one that cannot be
// listed, yields a notice that marks the run incomplete: an empty report must never read as all clear (DR-8). An FS
// that panics or calls "." invalid cannot be run at all, so it is refused as invalid input instead.
func rootNotice(fsys fs.FS) (Notice, bool, error) {
	entries, err := listRoot(fsys)
	switch {
	case errors.Is(err, ErrInvalidInput):
		return Notice{}, false, err
	case errors.Is(err, fs.ErrInvalid):
		return Notice{}, false, fmt.Errorf("%w: FS calls its root invalid", ErrInvalidInput)
	case err != nil:
		return Notice{Code: NoticeUnreadableDirectory, Path: ".", Incomplete: true, Detail: NoticeDetail{Reason: fileErrorReason(err)}}, true, nil
	case len(entries) > 0:
		return Notice{Code: NoticeCheckFailed, Path: ".", Incomplete: true, Detail: NoticeDetail{Reason: ReasonChecksNotImplemented}}, true, nil
	}
	return Notice{}, false, nil
}

// listRoot turns a panic inside the caller's FS, which is what a nil pointer stored in Input.FS usually causes, into
// an invalid-input error that carries the panic value. It decides by whether the listing returned, not by the value
// recover gives, because recover returns nil for panic(nil) when GODEBUG sets panicnil=1, and a nil there would read
// as an empty root.
func listRoot(fsys fs.FS) (entries []fs.DirEntry, err error) {
	returned := false
	defer func() {
		if !returned {
			entries, err = nil, fmt.Errorf("%w: FS panicked listing its root: %v", ErrInvalidInput, recover())
		}
	}()
	entries, err = fs.ReadDir(fsys, ".")
	returned = true
	return entries, err
}
