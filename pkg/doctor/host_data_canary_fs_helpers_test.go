package doctor_test

import (
	"fmt"
	"io/fs"
)

// canary is a string an FS puts into everything it hands the library that could carry host data. No report and no
// error Run returns may hold it (consensus panel Q18b).
const canary = "CANARY-7f3a"

// canaryFS wraps an FS that reads links. It fails the calls failing names, by operation and path, with errors whose
// text, path, wrapped errors and kind all hold the canary, and hands out file information whose owner and local time
// hold it too.
type canaryFS struct {
	base    fs.ReadLinkFS
	failing map[string]bool
}

// canaryError is an FS error whose text holds the canary and whose kind is kind.
type canaryError struct{ kind error }

func (e canaryError) Error() string { return canary + " at /home/" + canary + ": " + e.kind.Error() }
func (e canaryError) Unwrap() error { return e.kind }

func (c canaryFS) fail(op, name string) error {
	if !c.failing[op+":"+name] {
		return nil
	}
	return fmt.Errorf("%s wrapped: %w", canary, &fs.PathError{Op: op, Path: "/home/" + canary + "/" + name, Err: canaryError{kind: fs.ErrPermission}})
}

func (c canaryFS) Open(name string) (fs.File, error) {
	if err := c.fail("open", name); err != nil {
		return nil, err
	}
	file, err := c.base.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canary, err)
	}
	return canaryFile{File: file, fs: c, name: name}, nil
}

func (c canaryFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if err := c.fail("readdir", name); err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(c.base, name)
	wrapped := make([]fs.DirEntry, len(entries))
	for i, entry := range entries {
		wrapped[i] = canaryEntry{DirEntry: entry}
	}
	if err != nil {
		err = fmt.Errorf("%s: %w", canary, err)
	}
	return wrapped, err
}

func (c canaryFS) ReadLink(name string) (string, error) {
	if err := c.fail("readlink", name); err != nil {
		return "", err
	}
	text, err := c.base.ReadLink(name)
	if err != nil {
		return "", fmt.Errorf("%s: %w", canary, err)
	}
	return text, nil
}
