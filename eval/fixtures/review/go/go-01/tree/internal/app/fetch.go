// Package app holds stockroom's use cases.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"

	"example.com/stockroom/internal/domain"
)

// ObjectReader copies the content of a stored object.
type ObjectReader interface {
	Copy(ctx context.Context, bucket, key string, w io.Writer) (int64, error)
}

// FileSaver creates a file whose content fill writes. The file does not appear
// when fill fails.
type FileSaver interface {
	Save(path string, fill func(io.Writer) error) error
}

// Fetcher downloads single objects.
type Fetcher struct {
	Objects ObjectReader
	Files   FileSaver
}

// Fetch saves one object to dest and returns its size.
func (f Fetcher) Fetch(ctx context.Context, bucket, key, dest string) (int64, error) {
	if err := errors.Join(domain.CheckBucket(bucket), domain.CheckKey(key)); err != nil {
		return 0, err
	}
	if dest == "" {
		return 0, errors.New("no destination file")
	}
	var size int64
	err := f.Files.Save(dest, func(w io.Writer) error {
		n, err := f.Objects.Copy(ctx, bucket, key, w)
		size = n
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("fetch %s/%s: %w", bucket, key, err)
	}
	return size, nil
}
