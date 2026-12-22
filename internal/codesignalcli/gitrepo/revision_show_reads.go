package gitrepo

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// NewRevisionFileReaderThrough is NewRevisionFileReader with the git child, the wall time of one request and the
// most bytes one file may have given by the caller, so that a caller that holds its own seam for the child, or
// its own numbers for a read, starts the reader through them.
func NewRevisionFileReaderThrough(build func(ctx context.Context, dir string, args ...string) *exec.Cmd, wall time.Duration, objectBytes int64, dir, revisionSHA string) (*RevisionFileReader, error) {
	return newRevisionFileReader(build, fileStreamBudget{wall: wall, object: objectBytes}, dir, revisionSHA)
}

// Show is Next for a caller that read the file with one bounded `git show <revision>:<path>` before and keeps
// the errors that read had. A file past the limit is the *BoundError of a git that printed more than the read
// may hold, and the reader is ready for the next request; a git that does not answer in time is the
// *BoundError of a git that timed out. Both read as the messages that read had, which callers print.
// Any other failure is returned as Next returns it, and the reader is not to be used again: a request that
// failed part way leaves the answer to the one after it unreadable.
func (r *RevisionFileReader) Show(path string) ([]byte, error) {
	content, err := r.Next(path)
	var tooLarge *ObjectTooLargeError
	if errors.As(err, &tooLarge) {
		return nil, StdoutExceeded(tooLarge.Limit)
	}
	var bound *BoundError
	if errors.As(err, &bound) && bound.Kind == BoundTimeout {
		return nil, &BoundError{Kind: BoundTimeout, message: fmt.Sprintf("git execution timed out after %s", r.budget.wall)}
	}
	return content, err
}

// StdoutExceeded is the *BoundError a read of more than limit bytes returns, worded as a bounded `git show` words it.
func StdoutExceeded(limit int64) error {
	return &BoundError{Kind: BoundStdout, message: fmt.Sprintf("git stdout exceeded %d-byte budget", limit)}
}
