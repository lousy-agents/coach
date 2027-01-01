// Package localdir reads and writes local copies of a bucket.
package localdir

import (
	"context"
	"fmt"
	"io/fs"
	"os"

	"example.com/stockroom/internal/domain"
)

// Dir is a directory that mirrors a bucket.
type Dir string

// Objects walks the directory. Only regular files count, so a link never
// brings in something from outside the copy.
func (d Dir) Objects(ctx context.Context) ([]domain.Object, error) {
	info, err := os.Stat(string(d))
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", string(d))
	}
	var objects []domain.Object
	err = fs.WalkDir(os.DirFS(string(d)), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		objects = append(objects, domain.Object{Key: name, Size: info.Size()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return objects, nil
}
