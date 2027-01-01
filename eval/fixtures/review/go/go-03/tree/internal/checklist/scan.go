package checklist

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"
)

const readers = 8

// Scan reads every list below the root of a file system and passes it to visit.
// Several goroutines call visit at the same time. The first error stops the scan.
func Scan(ctx context.Context, files fs.FS, visit func(List) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	names := make(chan string)
	var wg sync.WaitGroup
	for range readers {
		wg.Go(func() {
			for name := range names {
				if err := read(files, name, visit); err != nil {
					cancel(err)
				}
			}
		})
	}
	err := sendNames(ctx, files, names)
	close(names)
	wg.Wait()
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return err
}

func sendNames(ctx context.Context, files fs.FS, names chan<- string) error {
	return fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.EqualFold(path.Ext(name), ".txt") {
			return nil
		}
		select {
		case names <- name:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
}

func read(files fs.FS, name string, visit func(List) error) error {
	text, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	l, err := Parse(string(text))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	l.File = name
	return visit(l)
}
