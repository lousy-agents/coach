package doctor

import (
	"errors"
	"io/fs"
)

// fsCall runs one call into the caller's FS and reports whether the walk may go on. It notices cancellation between
// calls, so an FS call that blocks keeps the run waiting until it returns. A panic in the caller's FS, which is a bug
// there, ends the run with ErrInvalidInput and the constant reason "FS panicked", instead of crashing the caller; the
// panic value is the caller's own data and never reaches the error (consensus panel Q18b). It decides by
// whether the call returned, not by the value recover gives, because recover returns nil for panic(nil) when
// GODEBUG sets panicnil=1.
func (w *walker) fsCall(call func()) bool {
	if !w.callReturned(call) {
		return false
	}
	if err := w.ctx.Err(); err != nil {
		w.endByContext(err)
		return false
	}
	return true
}

// contextLive reports whether the run's context is still live, for a long FS call to ask between its parts; fsCall
// ends the run once the call returns.
func (w *walker) contextLive() bool {
	return w.ctx.Err() == nil
}

func (w *walker) callReturned(call func()) (returned bool) {
	defer func() {
		if !returned {
			recover()
			w.end(errFSPanicked)
		}
	}()
	call()
	return true
}

// endByContext ends the run with the context's own error, which Run returns as it is.
func (w *walker) endByContext(err error) {
	w.contextEnded = true
	w.end(err)
}

func (w *walker) end(err error) {
	if w.err == nil {
		w.err = err
	}
	w.stopped = true
}

// unreadableDirectory records a directory that could not be listed. An FS that calls its own root invalid cannot be
// run at all, so it is refused as invalid input instead.
func (w *walker) unreadableDirectory(path string, err error) {
	if path == "." && errors.Is(err, fs.ErrInvalid) {
		w.end(errRootInvalid)
		return
	}
	w.notice(NoticeUnreadableDirectory, path, reasonDetail(fileErrorReason(err)))
}

// stepsBetweenChecks is how many steps of work the walk takes between looks at its context, so a search or a copy over
// listings it already read, which makes no FS call, still ends soon after the caller cancels (review round 5, R5-H1).
const stepsBetweenChecks = 1024

// step counts one step of work beyond an FS call and reports whether the walk may go on, ending it when the context
// has ended.
func (w *walker) step() bool { return w.workSteps(1) }

// workSteps is step for n steps counted together.
func (w *walker) workSteps(n int) bool {
	w.work += n
	if w.work >= w.nextCheck {
		w.nextCheck = w.work + stepsBetweenChecks
		if err := w.ctx.Err(); err != nil {
			w.endByContext(err)
		}
	}
	return !w.stopped
}
