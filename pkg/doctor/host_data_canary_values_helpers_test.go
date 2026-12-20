package doctor_test

import (
	"fmt"
	"io/fs"
	"time"
)

// canaryInfo is file information whose owner and modification time hold the canary.
type canaryInfo struct{ fs.FileInfo }

func (canaryInfo) Sys() any { return struct{ Owner string }{Owner: canary} }

func (canaryInfo) ModTime() time.Time {
	return time.Date(2026, 12, 20, 18, 0, 0, 0, time.FixedZone(canary, 3600))
}

type canaryEntry struct{ fs.DirEntry }

func (e canaryEntry) Info() (fs.FileInfo, error) {
	info, err := e.DirEntry.Info()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canary, err)
	}
	return canaryInfo{FileInfo: info}, nil
}

// canaryFile fails Read and Close where its FS's failing names them, with errors that hold the canary.
type canaryFile struct {
	fs.File
	fs   canaryFS
	name string
}

func (f canaryFile) Read(p []byte) (int, error) {
	if err := f.fs.fail("read", f.name); err != nil {
		return 0, err
	}
	return f.File.Read(p)
}

func (f canaryFile) Close() error {
	if err := f.fs.fail("close", f.name); err != nil {
		_ = f.File.Close()
		return err
	}
	return f.File.Close()
}

func (f canaryFile) Stat() (fs.FileInfo, error) {
	info, err := f.File.Stat()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canary, err)
	}
	return canaryInfo{FileInfo: info}, nil
}

// panickingCanaryFS panics with a value that holds the canary when the root is listed.
type panickingCanaryFS struct{ fs.ReadLinkFS }

func (panickingCanaryFS) ReadDir(string) ([]fs.DirEntry, error) {
	panic(fmt.Errorf("%s: listing /home/%s", canary, canary))
}
