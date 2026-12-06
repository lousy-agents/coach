package worktreeoverlay

// IsSymlink reports whether name reads from the base snapshot and the base records it as a symbolic link. A path the
// overlay holds from disk, or hides, is not the base's entry.
func (o *overlayFS) IsSymlink(name string) bool {
	if _, overlaid := o.files[name]; overlaid || o.hidden[name] || o.dirs[name] {
		return false
	}
	links, ok := o.base.(interface{ IsSymlink(string) bool })
	return ok && links.IsSymlink(name)
}
