package revisionfs

import (
	"errors"
	"sync"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
)

// blobReads reads the files of one revision through one `git cat-file --batch` process, started at the first read,
// so that the cost of reading a file is a request and not a process: a revision of thousands of files was read
// by thousands of `git show` children, half of a scan's wall time (#976).
//
// The reader serves one request at a time, so the reads of one revision are taken in turn. Close ends the process,
// and a read after it starts another, so ending a reader early or twice costs a start and never an answer.
type blobReads struct {
	mu     sync.Mutex
	reader *gitrepo.RevisionFileReader
	start  func(wall time.Duration, object int64) (*gitrepo.RevisionFileReader, error)
	wall   time.Duration
	object int64
}

// read returns the file as one bounded `git show` of it returned it, with handled true. It returns handled false,
// and no error, for every case where it cannot give that answer, such as a git that cannot start or a file the
// batch could not answer. The caller then reads the file with `git show`, so that the failure is the one git
// itself reports.
//
// listedSize is the size the listing of the revision gave the blob. A blob past the limit is refused without asking
// git, because git would inflate and print every byte of it only for the batch to read past them, at a cost that
// grows with the file.
func (b *blobReads) read(name string, listedSize int64) (content []byte, handled bool, err error) {
	if listedSize > b.object {
		return nil, true, gitrepo.StdoutExceeded(b.object)
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.reader == nil {
		reader, err := b.start(b.wall, b.object)
		if err != nil {
			return nil, false, nil
		}
		b.reader = reader
	}
	content, err = b.reader.Show(name)
	if err == nil {
		return content, true, nil
	}
	var bound *gitrepo.BoundError
	if !errors.As(err, &bound) {
		b.end()
		return nil, false, nil
	}
	if bound.Kind != gitrepo.BoundStdout {
		b.end()
	}
	return nil, true, err
}

func (b *blobReads) close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.end()
}

func (b *blobReads) end() {
	if b.reader != nil {
		b.reader.Close()
		b.reader = nil
	}
}

func newBlobReads(dir, revision string) *blobReads {
	return &blobReads{
		wall:   snapshotGitTimeout,
		object: maxSnapshotFileBytes,
		start: func(wall time.Duration, object int64) (*gitrepo.RevisionFileReader, error) {
			return gitrepo.NewRevisionFileReaderThrough(snapshotGitCommandContext, wall, object, dir, revision)
		},
	}
}
