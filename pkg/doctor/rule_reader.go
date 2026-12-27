package doctor

import (
	"context"
	"io/fs"
	"sync"
)

// admittedFiles maps each path the walk admitted as a file to the real file the walk found there, the same for every
// rule of a run.
type admittedFiles map[string]string

func (w *walker) admittedFiles() admittedFiles {
	files := make(admittedFiles, len(w.files))
	for _, file := range w.scope.among(w.files) {
		files[file.path] = file.real
	}
	return files
}

// ruleReader is the FileReader one rule's Check is given. It reads the real file behind an admitted path, so what a
// rule reads at a link's path is the file the walk resolved, inside the tree.
type ruleReader struct {
	ctx   context.Context
	fsys  fs.FS
	files admittedFiles
	limit int64
	// scope is what a scoped run covers, nil in a full one.
	scope *runScope
	// mu guards closed, set once Check has returned, and panicked, set once the FS has panicked during a read, which
	// ends the run; a rule may read from several goroutines.
	mu       sync.Mutex
	closed   bool
	panicked bool
}

func (w *walker) newRuleReader(files admittedFiles) *ruleReader {
	return &ruleReader{ctx: w.ctx, fsys: w.fsys, files: files, limit: w.limits.MaxFileBytes, scope: w.scope}
}

// ReadFile reads an admitted path. Once Check has returned, fs.ErrClosed comes before the context's error, before a read
// and after one, as with a closed os.File (consensus panel round 17, Q8).
func (r *ruleReader) ReadFile(name string) ([]byte, error) {
	if r.isClosed() {
		return nil, errReaderClosed
	}
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	real, admitted := r.files[name]
	if !admitted {
		if r.scope != nil && !r.scope.asked[name] {
			return nil, ErrOutOfScope
		}
		return nil, errNotAdmitted
	}
	return r.read(real)
}

func (r *ruleReader) read(real string) ([]byte, error) {
	var content []byte
	var err error
	if !callRule(func() { content, err = readAtMost(r.fsys, real, r.limit, r.live) }) {
		r.mu.Lock()
		r.panicked = true
		r.mu.Unlock()
		return nil, errFSPanicked
	}
	switch {
	case r.isClosed():
		return nil, errReaderClosed
	case r.ctx.Err() != nil:
		return nil, r.ctx.Err()
	case err != nil:
		return nil, readErrorOf(err)
	case int64(len(content)) > r.limit:
		return nil, errReadTooLarge
	}
	return content, nil
}

// live lets a long read end once the caller's context has ended or the rule has returned.
func (r *ruleReader) live() bool {
	return r.ctx.Err() == nil && !r.isClosed()
}

func (r *ruleReader) isClosed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}

// close ends the reader once Check has returned, and reports whether the FS panicked during one of its reads.
func (r *ruleReader) close() (panicked bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	return r.panicked
}
