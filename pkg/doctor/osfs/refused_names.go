package osfs

import "io/fs"

// opened refuses an access before it reaches the root: through a value Open did not return, or with a name that is
// not a valid fs.FS name, such as an absolute path. On Windows it answers that nothing is there for a name Windows
// programs cannot normally create, as every other OS does for a file it does not hold. os.Root's own answer differs by
// the name: that the path is invalid, that it could not be read, or, for one that ends in a dot or a space, the file
// without that ending.
func (f *FS) opened(op, name string) error {
	if f == nil || f.fsys == nil || !fs.ValidPath(name) {
		return &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	if f.windows && !isWindowsPath(name) {
		return &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
	}
	return nil
}
