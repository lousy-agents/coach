package osfs

import (
	"errors"
	"io"
	"io/fs"
)

// errOther stands in for an error of any kind not listed in errorKinds, whose text could hold the host path.
var errOther = errors.New("the file system refused the operation")

// errorKinds are the kinds an error keeps through pathError, in the order they are looked for.
var errorKinds = []error{fs.ErrNotExist, fs.ErrPermission, fs.ErrExist, fs.ErrInvalid, fs.ErrClosed}

// pathError replaces err, which os.Root fills with the host path, with one that names name, the path the caller gave,
// and keeps only its kind.
func pathError(op, name string, err error) error {
	if err == nil {
		return nil
	}
	return &fs.PathError{Op: op, Path: name, Err: errorKind(err)}
}

func errorKind(err error) error {
	for _, kind := range errorKinds {
		if errors.Is(err, kind) {
			return kind
		}
	}
	return errOther
}

// fileError is pathError for a file's own operations, which must return io.EOF itself at the end of the file or the
// listing, as io.Reader and fs.ReadDirFile document.
func fileError(op, name string, err error) error {
	if err == io.EOF {
		return io.EOF
	}
	return pathError(op, name, err)
}
