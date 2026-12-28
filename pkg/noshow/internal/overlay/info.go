package overlay

import (
	"io/fs"
	"time"
)

const (
	editedFileMode   = fs.FileMode(0o444)
	editedFolderMode = fs.ModeDir | 0o555
)

// editedInfo describes a file or folder that an edit makes.
type editedInfo struct {
	name string
	size int64
	mode fs.FileMode
}

func (i editedInfo) Name() string { return i.name }

func (i editedInfo) Size() int64 { return i.size }

func (i editedInfo) Mode() fs.FileMode { return i.mode }

func (i editedInfo) ModTime() time.Time { return time.Time{} }

func (i editedInfo) IsDir() bool { return i.mode.IsDir() }

func (i editedInfo) Sys() any { return nil }

// linkedInfo describes a file by the name of a link that leads to it.
type linkedInfo struct {
	fs.FileInfo
	name string
}

func (i linkedInfo) Name() string { return i.name }

// pathError gives err, one of an overlay's own, the path that was asked for. One of the file system below it stays as it
// is.
func pathError(op, name string, err error) error {
	if err == fs.ErrInvalid || err == fs.ErrNotExist {
		return &fs.PathError{Op: op, Path: name, Err: err}
	}
	return err
}
