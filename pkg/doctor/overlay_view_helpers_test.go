package doctor_test

import (
	"errors"
	"fmt"
	"io/fs"
)

// seenAt tells all that fsys says of name, but for permissions, times and the words of an error.
func seenAt(fsys fs.FS, name string) string {
	content, readErr := fs.ReadFile(fsys, name)
	seen := fmt.Sprintf("read %q %s", content, errorKind(readErr))
	info, statErr := fs.Stat(fsys, name)
	seen += "; stat " + describeInfo(info, statErr)
	entries, listErr := fs.ReadDir(fsys, name)
	seen += "; list " + errorKind(listErr)
	for _, entry := range entries {
		seen += fmt.Sprintf(" %s(%s)", entry.Name(), entry.Type().Type())
	}
	if links, hasLinks := fsys.(fs.ReadLinkFS); hasLinks {
		text, linkErr := links.ReadLink(name)
		info, lstatErr := links.Lstat(name)
		seen += "; lstat " + describeInfo(info, lstatErr) + fmt.Sprintf("; link %q %t", text, linkErr == nil)
	}
	return seen
}

func describeInfo(info fs.FileInfo, err error) string {
	if err != nil {
		return errorKind(err)
	}
	if info.IsDir() {
		return "folder"
	}
	return fmt.Sprintf("%s %d", info.Mode().Type(), info.Size())
}

func errorKind(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, fs.ErrNotExist):
		return "not there"
	case errors.Is(err, fs.ErrPermission):
		return "refused"
	}
	return "failed"
}
