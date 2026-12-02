package codesignalcli

import (
	"io/fs"
	"strings"
	"testing/fstest"
)

// withPendingFiles is snapshot with each pending .json path that it lacks shown as an empty file. A base the working tree
// adds is in no revision, and the collector resolves an extends spec only to a file that exists, so without the stub an
// untracked base is never a target. The stub is read for existence only: the overlay reads the real file afterwards.
func withPendingFiles(snapshot fs.FS, pending []string) fs.FS {
	stubs := fstest.MapFS{}
	for _, name := range pending {
		if strings.HasSuffix(name, ".json") {
			stubs[name] = &fstest.MapFile{}
		}
	}
	return stubbedSnapshot{base: snapshot, stubs: stubs}
}

type stubbedSnapshot struct {
	base  fs.FS
	stubs fstest.MapFS
}

func (s stubbedSnapshot) Open(name string) (fs.File, error) {
	file, err := s.base.Open(name)
	if err == nil {
		return file, nil
	}
	if _, stubbed := s.stubs[name]; stubbed {
		return s.stubs.Open(name)
	}
	return nil, err
}
