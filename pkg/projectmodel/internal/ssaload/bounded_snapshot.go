package ssaload

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"regexp"
	"strings"
)

// boundedSnapshot fails the copy once more bytes have been read than remaining. The sizes a snapshot lists can
// be less than what reading it gives, as for a submodule entry, so the listing alone does not bound a copy.
type boundedSnapshot struct {
	snapshot  fs.FS
	remaining int64
}

func (b *boundedSnapshot) Open(name string) (fs.File, error) {
	file, err := b.snapshot.Open(name)
	if err != nil {
		return nil, err
	}
	bounded := &boundedFile{File: file, snapshot: b}
	if strings.HasSuffix(name, ".go") {
		return withoutEmbeds(bounded)
	}
	return bounded, nil
}

// embedDirective starts a line that makes the compiler put files into a package.
var embedDirective = regexp.MustCompile(`(?m)^([ \t]*)//go:embed([ \t])`)

// withoutEmbeds reads a Go source with its embed directives made ordinary comments of the same length. Nothing
// the search reads depends on what a variable embeds, and each package that embeds a tree has a copy of it
// compiled into go's temporary directory and build cache, which no limit on the copy bounds.
func withoutEmbeds(file fs.File) (fs.File, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	data = embedDirective.ReplaceAll(data, []byte("${1}//go.embed${2}"))
	return &rewrittenFile{File: file, content: bytes.NewReader(data)}, nil
}

type rewrittenFile struct {
	fs.File
	content *bytes.Reader
}

func (f *rewrittenFile) Read(p []byte) (int, error) { return f.content.Read(p) }

func (b *boundedSnapshot) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(b.snapshot, name)
}

func (b *boundedSnapshot) ReadLink(name string) (string, error) {
	return fs.ReadLink(b.snapshot, name)
}

func (b *boundedSnapshot) Lstat(name string) (fs.FileInfo, error) {
	return fs.Lstat(b.snapshot, name)
}

type boundedFile struct {
	fs.File
	snapshot *boundedSnapshot
}

func (f *boundedFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	if f.snapshot.remaining -= int64(n); f.snapshot.remaining < 0 {
		return 0, ErrSnapshotTooLarge
	}
	return n, err
}
