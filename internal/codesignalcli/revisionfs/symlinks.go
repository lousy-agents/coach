package revisionfs

// IsSymlink reports whether the revision records name as a symbolic link. Such an entry is served as a file whose bytes
// are the link text, as git stores it, so a reader that must not follow links asks here instead of looking at its mode.
func (fsys *revisionFS) IsSymlink(name string) bool {
	return fsys.symlinks[name]
}
