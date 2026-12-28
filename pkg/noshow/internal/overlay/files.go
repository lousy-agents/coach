package overlay

import (
	"bytes"
	"io"
	"io/fs"
	"path"
	"slices"
)

// open returns the file or folder that name leads to.
func (t *tree) open(name string) (fs.File, error) {
	real, isInside := t.resolve(name, true)
	if !isInside {
		return t.base.Open(name)
	}
	content, written := t.written[real]
	switch {
	case written:
		return &editedFile{Reader: bytes.NewReader(content), info: editedInfo{name: path.Base(name), size: int64(len(content)), mode: editedFileMode}}, nil
	case t.isEdited(real):
		entries, err := t.list(real)
		if err != nil {
			return nil, err
		}
		info, err := t.look(real)
		if err != nil {
			return nil, err
		}
		return &editedFolder{info: linkedInfo{FileInfo: info, name: path.Base(name)}, entries: entries}, nil
	case t.isRemoved(real):
		return nil, fs.ErrNotExist
	}
	return t.base.Open(real)
}

// editedFile is an open file that an edit makes.
type editedFile struct {
	*bytes.Reader
	info editedInfo
}

func (f *editedFile) Stat() (fs.FileInfo, error) { return f.info, nil }

func (f *editedFile) Close() error { return nil }

// editedFolder is an open folder whose listing the edits change.
type editedFolder struct {
	info    fs.FileInfo
	entries []fs.DirEntry
}

func (f *editedFolder) Stat() (fs.FileInfo, error) { return f.info, nil }

func (f *editedFolder) Close() error { return nil }

func (f *editedFolder) Read([]byte) (int, error) { return 0, fs.ErrInvalid }

// ReadDir implements fs.ReadDirFile.
func (f *editedFolder) ReadDir(n int) ([]fs.DirEntry, error) {
	next := f.entries
	if n > 0 {
		if len(next) == 0 {
			return nil, io.EOF
		}
		next = next[:min(n, len(next))]
	}
	f.entries = f.entries[len(next):]
	return slices.Clone(next), nil
}
