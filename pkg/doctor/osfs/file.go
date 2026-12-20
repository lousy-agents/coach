package osfs

import "io/fs"

// file is a file an FS opened. It hides the *os.File, whose Name is the host path, and passes every error through
// fileError.
type file struct {
	f    fs.File
	name string
}

func (f *file) Read(b []byte) (int, error) {
	n, err := f.f.Read(b)
	return n, fileError("read", f.name, err)
}

func (f *file) Stat() (fs.FileInfo, error) {
	info, err := f.f.Stat()
	return wrapInfo(info), fileError("stat", f.name, err)
}

func (f *file) Close() error {
	return fileError("close", f.name, f.f.Close())
}

// dirFile is a file that can also be listed, as every *os.File can, a directory or not.
type dirFile struct {
	file
	lister fs.ReadDirFile
}

func (d *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	entries, err := d.lister.ReadDir(n)
	return wrapEntries(entries), fileError("readdir", d.name, err)
}

func wrapFile(opened fs.File, name string) fs.File {
	if lister, ok := opened.(fs.ReadDirFile); ok {
		return &dirFile{file: file{f: opened, name: name}, lister: lister}
	}
	return &file{f: opened, name: name}
}
