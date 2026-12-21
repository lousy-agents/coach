package doctor

import (
	"io"
	"io/fs"
	"math"
	"slices"
)

// readIgnoreFile opens and reads the regular file at real, recording the result so a check that reads the same file
// later reuses it (consensus panel Q16). One that cannot be read, or is larger than max_file_bytes, applies nothing
// and gets a notice that marks the run incomplete, because a rule it holds could include a file the run would leave
// out (consensus panel round 8, Q19 point 3). One that would take the run's total past max_ignore_bytes is not
// compiled (consensus panel round 10, Q21).
func (w *walker) readIgnoreFile(real string) (ignoreFile, bool) {
	var content []byte
	var err error
	if !w.fsCall(func() { content, err = readAtMost(w.fsys, real, w.limits.MaxFileBytes) }) {
		return ignoreFile{}, false
	}
	w.opened[real] = err
	switch {
	case err != nil:
		return ignoreFile{real: real, problem: Notice{Code: NoticeUnreadableFile, Detail: reasonDetail(fileErrorReason(err))}}, true
	case int64(len(content)) > w.limits.MaxFileBytes:
		detail := NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes}
		return ignoreFile{real: real, problem: Notice{Code: NoticeLimitReached, Detail: detail}}, true
	}
	if int64(len(content)) > w.limits.MaxIgnoreBytes-w.ignoreBytes {
		detail := NoticeDetail{Limit: "max_ignore_bytes", Value: w.limits.MaxIgnoreBytes}
		return ignoreFile{real: real, problem: Notice{Code: NoticeLimitReached, Detail: detail}, overBudget: true}, true
	}
	w.ignoreBytes += int64(len(content))
	return ignoreFile{real: real, rules: parseIgnoreFile(content, w.step)}, true
}

// readAtMost reads the file name, but no more than limit+1 bytes, so a file over the limit is known as such without
// reading it whole. A limit of the largest int64 reads to the end, since one byte more would wrap to a negative count
// that reads nothing (review round 1, M2).
func readAtMost(fsys fs.FS, name string, limit int64) ([]byte, error) {
	file, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	content, readErr := readUpTo(file, min(limit, math.MaxInt64-1)+1)
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	return content, closeErr
}

// zeroReadsAllowed is how many reads in a row may return no bytes and no error before the read gives up, as
// bufio.Reader does, so a broken FS whose Read never moves on cannot hold the run inside one call (review round 1, L7).
const zeroReadsAllowed = 100

// readUpTo reads file to its end, or until it holds max bytes, doubling its buffer as it goes so the bytes it allocates
// stay within twice what it reads, and fails with io.ErrNoProgress once the file returns
// nothing and no error zeroReadsAllowed times in a row.
func readUpTo(file io.Reader, max int64) ([]byte, error) {
	content := make([]byte, 0, min(max, 512))
	for empty := 0; int64(len(content)) < max; {
		if len(content) == cap(content) {
			content = slices.Grow(content, cap(content))
		}
		chunk := content[len(content):min(int64(cap(content)), max)]
		n, err := file.Read(chunk)
		content = content[:len(content)+n]
		if err != nil || n > 0 {
			empty = 0
		} else if empty++; empty >= zeroReadsAllowed {
			return content, io.ErrNoProgress
		}
		if err != nil {
			return content, ignoreEOF(err)
		}
	}
	return content, nil
}

func ignoreEOF(err error) error {
	if err == io.EOF {
		return nil
	}
	return err
}
