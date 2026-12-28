package osfs

import (
	"io/fs"
	"os"
	"strings"
	"time"
)

// fileInfo hides what a FileInfo from os.Root holds about the host: Sys, with the owner's user and group ids, and
// ModTime, in the machine's time zone. Name, Size, Mode and IsDir pass through (review round 2, R2-M7).
type fileInfo struct {
	fs.FileInfo
}

func (fileInfo) ModTime() time.Time { return time.Time{} }

func (fileInfo) Sys() any { return nil }

func wrapInfo(info fs.FileInfo) fs.FileInfo {
	if info == nil {
		return nil
	}
	return fileInfo{info}
}

// dirEntry is a listed entry whose Info hides the host as fileInfo does.
type dirEntry struct {
	fs.DirEntry
}

func (d dirEntry) Info() (fs.FileInfo, error) {
	info, err := d.DirEntry.Info()
	return wrapInfo(info), err
}

// wrapEntries wraps a listing in a new slice, so the one os.Root returned is left as it was.
func wrapEntries(entries []fs.DirEntry) []fs.DirEntry {
	if entries == nil {
		return nil
	}
	wrapped := make([]fs.DirEntry, len(entries))
	for i, entry := range entries {
		wrapped[i] = dirEntry{entry}
	}
	return wrapped
}

// absoluteLinkText stands for every link text that names a place outside the directory by its host path: the
// library reads text with a leading "/" as absolute, and no host path leaves osfs.
const absoluteLinkText = "/"

// hostLinkText is linkText for the OS this program runs on.
func hostLinkText(text string) string {
	return linkText(text, os.PathSeparator)
}

// linkText turns a link's raw text, in the form of a host whose path separator is separator, into the form the
// library reads literally: "/" separates and only a leading "/" is absolute (consensus panel Q17). On Windows a
// relative text's "\" becomes "/", which loses nothing because an NTFS name cannot hold "\" or ":", and text with a
// volume or root, such as C:\x, C:x, \x, \\server\share or \\?\C:\x, becomes absoluteLinkText. Elsewhere "\" and ":"
// are name characters and only text with a leading "/" changes, to absoluteLinkText.
func linkText(text string, separator byte) string {
	if separator == '\\' {
		return windowsLinkText(text)
	}
	if strings.HasPrefix(text, "/") {
		return absoluteLinkText
	}
	return text
}

func windowsLinkText(text string) string {
	if strings.HasPrefix(text, `\`) || strings.HasPrefix(text, "/") || hasVolumeName(text) {
		return absoluteLinkText
	}
	return strings.ReplaceAll(text, `\`, "/")
}

func hasVolumeName(text string) bool {
	return len(text) >= 2 && text[1] == ':' && ('a' <= text[0]|0x20 && text[0]|0x20 <= 'z')
}
