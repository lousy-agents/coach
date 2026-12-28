package osfs

// isWindowsPath reports a valid fs.FS path each of whose names Windows programs can normally create: one with no \, :,
// other reserved character or control byte, that does not end in a dot or a space, which Windows drops, so that a.md.
// would open a.md
// (https://learn.microsoft.com/windows/win32/fileio/naming-a-file, "Naming conventions"; review round 3, R3-M3).
func isWindowsPath(path string) bool {
	if path == "." {
		return true
	}
	for at := range len(path) {
		endsName := at+1 == len(path) || path[at+1] == '/'
		if isReservedInWindowsNames(path[at]) || endsName && (path[at] == '.' || path[at] == ' ') {
			return false
		}
	}
	return true
}

func isReservedInWindowsNames(c byte) bool {
	switch c {
	case '\\', '<', '>', ':', '"', '|', '?', '*':
		return true
	}
	return c < ' '
}
