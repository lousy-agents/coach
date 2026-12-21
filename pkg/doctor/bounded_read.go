package doctor

import (
	"errors"
	"io"
	"io/fs"
	"math"
)

// readAtMost reads the file name, but no more than limit+1 bytes, so a file over the limit is known as such without
// reading it whole. A limit of the largest int64 reads to the end, since one byte more would wrap to a negative count
// that reads nothing (review round 1, M2). It asks live whether the run may go on each time it has read another
// readCheckBytes, and gives up when it may not.
func readAtMost(fsys fs.FS, name string, limit int64, live func() bool) ([]byte, error) {
	file, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	most := min(limit, math.MaxInt64-1) + 1
	content, readErr := readUpTo(file, most, statedReadBytes(file, most), live)
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	return content, closeErr
}

// zeroReadsAllowed is how many reads in a row may return no bytes and no error before the read gives up, as
// bufio.Reader does, so a broken FS whose Read never moves on cannot hold the run inside one call (review round 1, L7).
const zeroReadsAllowed = 100

// readCheckBytes is how many bytes a read takes between looks at the run's context. A large file is otherwise one
// span the run cannot end: 4 MiB took about 30 ms under the race detector here and over 100 ms on CI (PR 1408). A
// file smaller than this is read with no extra look, so the looks a run makes over small files do not change.
const readCheckBytes = 256 << 10

// errRunEnded is what a read returns when live reports that the run has ended; the caller then sees the run end.
var errRunEnded = errors.New("doctor: run ended during a read")

// errReadCount is what a read returns when the FS's Read reports a count outside the buffer it was given, which
// io.Reader forbids; the file is then unreadable (review round 5, R5-L1).
var errReadCount = errors.New("doctor: the FS read a count outside its buffer")

// readUpTo reads file to its end, or until it holds max bytes. Its buffer starts at the stated size, but no larger than
// statTrustBytes and a byte, and grows when it fills, as growth says: while it grows toward the stated size, no buffer
// is more than statedGrowth times what the file has delivered, whatever the file claims, and past it the buffer
// doubles, never past max. A file whose size Stat gives honestly ends in a buffer of just its size. It fails with
// io.ErrNoProgress once the file returns nothing and no error zeroReadsAllowed times in a row, with errReadCount on a
// count outside the buffer, and with errRunEnded once live reports false.
func readUpTo(file io.Reader, max, stated int64, live func() bool) ([]byte, error) {
	initial := min(max, 512)
	if stated > 0 {
		initial = min(stated, statTrustBytes+1)
	}
	r := boundedRead{file: file, content: make([]byte, 0, initial), max: max, stated: stated, nextCheck: readCheckBytes,
		live: live}
	for int64(len(r.content)) < max {
		if done, err := r.next(); done {
			return r.content, err
		}
	}
	return r.content, nil
}

// boundedRead is one read in progress: what it holds, the size the file's Stat gave, where it next asks live, and how
// many empty reads came in a row.
type boundedRead struct {
	file      io.Reader
	content   []byte
	max       int64
	stated    int64
	nextCheck int64
	empty     int
	live      func() bool
}

// next reads once into the buffer, and reports whether the read is over and with what error.
func (r *boundedRead) next() (bool, error) {
	if len(r.content) == cap(r.content) {
		r.content = grownBy(r.content, r.growth())
	}
	chunk := r.content[len(r.content):min(int64(cap(r.content)), r.max, r.nextCheck)]
	n, err := r.file.Read(chunk)
	if n < 0 || n > len(chunk) {
		return true, errReadCount
	}
	r.content = r.content[:len(r.content)+n]
	switch {
	case !r.passCheck():
		return true, errRunEnded
	case err != nil:
		return true, ignoreEOF(err)
	case n > 0:
		r.empty = 0
		return false, nil
	}
	r.empty++
	return r.empty >= zeroReadsAllowed, emptyReadsError(r.empty)
}

// passCheck asks live whether the run may go on once the read has passed nextCheck.
func (r *boundedRead) passCheck() bool {
	if int64(len(r.content)) < r.nextCheck {
		return true
	}
	r.nextCheck += readCheckBytes
	return r.live()
}

func emptyReadsError(empty int) error {
	if empty >= zeroReadsAllowed {
		return io.ErrNoProgress
	}
	return nil
}

func ignoreEOF(err error) error {
	if err == io.EOF {
		return nil
	}
	return err
}
