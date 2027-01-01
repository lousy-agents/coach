// Package folder reads documents from a folder on disk.
package folder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"

	"example.com/readingroom/internal/domain"
)

// DefaultLimit is the size of the largest file that is read.
const DefaultLimit = 1 << 20

var (
	errTooLarge = errors.New("file is too large")
	errBinary   = errors.New("file is not text")
)

// Reader reads the files below one folder and never leaves it.
type Reader struct {
	root  *os.Root
	limit int64
}

// Open returns a reader that refuses files of more than limit bytes.
func Open(dir string, limit int64) (*Reader, error) {
	if limit < 1 {
		return nil, fmt.Errorf("the size limit must be positive, got %d", limit)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open folder: %w", err)
	}
	return &Reader{root: root, limit: limit}, nil
}

func (r *Reader) Close() error {
	return r.root.Close()
}

// List returns every name below the folder that is not a folder. A folder that
// cannot be opened is listed by its own name, so that reading it says why.
func (r *Reader) List(ctx context.Context) ([]string, error) {
	var names []string
	err := fs.WalkDir(r.root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if name == "." {
				return err
			}
			names = append(names, name)
			return fs.SkipDir
		}
		if !entry.IsDir() {
			names = append(names, name)
		}
		return nil
	})
	return names, err
}

// Read returns the document with the given name.
func (r *Reader) Read(name string) (domain.Document, error) {
	name = path.Clean(name)
	file, err := r.root.Open(name)
	if err != nil {
		return domain.Document{}, err
	}
	data, err := io.ReadAll(io.LimitReader(file, r.limit+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return domain.Document{}, err
	}
	if int64(len(data)) > r.limit {
		return domain.Document{}, errTooLarge
	}
	if looksBinary(data) {
		return domain.Document{}, errBinary
	}
	return domain.Document{Path: name, Text: string(data)}, nil
}
