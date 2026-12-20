package doctor_test

import (
	"context"
	"io/fs"
	"strings"
	"sync"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// callCounts are the calls a run made to its FS, and the deepest name it asked about, in segments.
type callCounts struct {
	calls, deepest, readDirs, links int
}

// fsCalls counts the calls a run makes to its FS.
type fsCalls struct {
	mu sync.Mutex
	callCounts
}

func (c *fsCalls) snapshot() callCounts {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.callCounts
}

func (c *fsCalls) record(name string, readDir, readLink bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	c.deepest = max(c.deepest, strings.Count(name, "/")+1)
	if readDir {
		c.readDirs++
	}
	if readLink {
		c.links++
	}
}

// countingFS counts every call a run makes to the FS it wraps.
type countingFS struct {
	fsys  fs.FS
	count *fsCalls
}

func (c countingFS) Open(name string) (fs.File, error) {
	c.count.record(name, false, false)
	return c.fsys.Open(name)
}

func (c countingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	c.count.record(name, true, false)
	return fs.ReadDir(c.fsys, name)
}

func (c countingFS) Lstat(name string) (fs.FileInfo, error) {
	c.count.record(name, false, false)
	return fs.Lstat(c.fsys, name)
}

func (c countingFS) ReadLink(name string) (string, error) {
	c.count.record(name, false, true)
	return fs.ReadLink(c.fsys, name)
}

// runCost runs a listing over fsys and returns its report, the walk's own work and the FS calls it made, which a
// spec checks against the size of the tree instead of timing the run: cost that grows with the square of the tree
// shows in the counts on any machine, while a wall-clock budget fails at random on a loaded one (review round 4,
// R4-M2). Absolute budgets B3 and B4 are left to Task 13's timing job (#1394).
func runCost(fsys fs.FS) (doctor.Report, int, callCounts) {
	count := &fsCalls{}
	report, work, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: countingFS{fsys: fsys, count: count}, ListFiles: true})
	Expect(err).NotTo(HaveOccurred())
	return report, work, count.snapshot()
}

// errCalls is a context that reports itself cancelled from the call to Err after the first after calls, so a spec
// can end a run at a chosen point without a clock.
type errCalls struct {
	mu    sync.Mutex
	calls int
	after int
}

func (e *errCalls) context() context.Context {
	return cancelAfterCalls{Context: context.Background(), calls: e}
}

type cancelAfterCalls struct {
	context.Context
	calls *errCalls
}

func (c cancelAfterCalls) Err() error {
	c.calls.mu.Lock()
	defer c.calls.mu.Unlock()
	c.calls.calls++
	if c.calls.calls > c.calls.after {
		return context.Canceled
	}
	return nil
}
