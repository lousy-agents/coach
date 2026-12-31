package ssaload

import "io/fs"

// boundedSnapshot fails the copy once more bytes have been read than remaining. The sizes a snapshot lists can
// be less than what reading it gives, as for a submodule entry, so the listing alone does not bound a copy.
type boundedSnapshot struct {
	snapshot  fs.FS
	remaining int64
}

func (b *boundedSnapshot) Open(name string) (fs.File, error) {
	file, err := b.snapshot.Open(name)
	if err != nil {
		return nil, err
	}
	return &boundedFile{File: file, snapshot: b}, nil
}

func (b *boundedSnapshot) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(b.snapshot, name)
}

func (b *boundedSnapshot) ReadLink(name string) (string, error) {
	return fs.ReadLink(b.snapshot, name)
}

func (b *boundedSnapshot) Lstat(name string) (fs.FileInfo, error) {
	return fs.Lstat(b.snapshot, name)
}

type boundedFile struct {
	fs.File
	snapshot *boundedSnapshot
}

func (f *boundedFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	if f.snapshot.remaining -= int64(n); f.snapshot.remaining < 0 {
		return 0, ErrSnapshotTooLarge
	}
	return n, err
}
