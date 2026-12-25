package osfs

import "io/fs"

// LinkText exposes linkText, which ReadLink applies to a link's raw text, so specs can try the Windows branch on any
// platform.
var LinkText = linkText

// WrapInfo and WrapEntries expose the wrappers that hide the host from what os.Root hands out.
var (
	WrapInfo    = wrapInfo
	WrapEntries = wrapEntries
)

// OverWindows is an FS that reads fsys, which answers as os.Root does on Windows, so specs can try the Windows branch on
// any platform.
func OverWindows(fsys fs.FS) *FS { return &FS{fsys: fsys, windows: true} }
