package doctor

import (
	"context"
	"errors"
)

// ErrInvalidInput is returned, with no report, for an Input that cannot be run.
var ErrInvalidInput = errors.New("doctor: invalid input")

// Run checks the tree in in.FS.
//
// It returns an error only for an Input it cannot run (wrapping ErrInvalidInput, with a zero Report; an FS that
// panics while listing its root is one, and the error carries the panic value) and for
// cancellation: when ctx ends during the run, Run returns the report built so far, with Complete false and a
// cancelled notice, together with ctx.Err(). Everything about the tree itself, including what could not be read, is
// in the report. Run notices cancellation between calls to the FS, so an FS call that blocks keeps Run waiting until
// it returns. Input is validated before the context is checked, and the context before the root is listed, so a
// cancelled run over an FS that cannot list its root returns a cancelled report, not an invalid-input error.
//
// This version has no check that reads the tree. It reports an empty tree complete and any other tree incomplete,
// with a check-failed notice, and it refuses Rules, Paths and any ignore setting or non-empty ignore content with
// ErrInvalidInput.
//
// Run panics only if the library's own embedded spec data is invalid, a defect its tests prevent; never because of
// Input or the tree.
func Run(ctx context.Context, in Input) (Report, error) {
	var a analyzer
	return a.run(ctx, in)
}
