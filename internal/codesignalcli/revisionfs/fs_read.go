package revisionfs

import (
	"fmt"
	"io"
	"io/fs"
)

func (f *revisionFS) ReadDir(name string) ([]fs.DirEntry, error) {
	clean, err := normalizeSnapshotName(name)
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}
	if !f.isDir[clean] {
		if f.isFile[clean] {
			return nil, &fs.PathError{Op: "readdir", Path: name, Err: fmt.Errorf("not a directory")}
		}
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	entries := f.children[clean]
	out := make([]fs.DirEntry, len(entries))
	copy(out, entries)
	return out, nil
}

func (f *revisionFS) ReadFile(name string) ([]byte, error) {
	clean, err := normalizeSnapshotName(name)
	if err != nil {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: fs.ErrInvalid}
	}
	if f.isDir[clean] {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fmt.Errorf("is a directory")}
	}
	if !f.isFile[clean] {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return f.readFile(clean)
}

// readFile reads a blob through the batch, and anything else, and any file the batch could not answer, with
// `git show`: a submodule entry whose commit the repository holds prints as the commit's log and not as its
// object, and a failure is worded by the git that failed, as it was before the batch.
func (f *revisionFS) readFile(clean string) ([]byte, error) {
	if !f.notBlob[clean] {
		if data, handled, err := f.blobs.read(clean, f.sizes[clean]); handled {
			return data, f.readFailure(clean, err)
		}
	}
	data, err := f.run(f.dir, maxSnapshotFileBytes, maxSnapshotGitStderr, snapshotGitTimeout, "show", f.revision+":"+clean)
	if err != nil {
		return nil, f.readFailure(clean, err)
	}
	return data, nil
}

func (f *revisionFS) readFailure(clean string, err error) error {
	if err == nil {
		return nil
	}
	return &fs.PathError{Op: "read", Path: clean, Err: fmt.Errorf("git show %s:%s: %w", f.revision, clean, err)}
}

// Close ends the process that reads the blobs. A read after it starts another, so it is safe to call at any
// time, more than once, and while the file system is still read.
func (f *revisionFS) Close() error {
	f.blobs.close()
	return nil
}

// Release ends the git process that a file system from New keeps for its reads, for a caller that has read all it
// will from it. It does nothing for any other file system, so a caller that is handed whichever file system its
// opener returned can release it. A read after Release starts the process again, so it is a request to end it early,
// never a promise that the file system is not read.
func Release(fsys fs.FS) {
	if closer, ok := fsys.(io.Closer); ok {
		_ = closer.Close()
	}
}
