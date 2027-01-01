package main

import (
	"context"
	"io/fs"

	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/deadline"
	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/nofollow"
	"github.com/lousy-agents/coach/pkg/noshow"
)

// scan runs noshow over the request's root. The deadline also ends a call to the file system that never returns, which
// noshow itself waits for.
func scan(ctx context.Context, asked request) (noshow.Report, *failure) {
	report, err := deadline.Within(ctx, func() (noshow.Report, error) {
		repository, err := openRoot(asked.root)
		if err != nil {
			return noshow.Report{}, err
		}
		defer repository.Close()
		return noshow.Run(ctx, noshow.Input{FS: repository, Ignore: asked.ignore, Limits: asked.limits, ListFiles: true})
	})
	switch {
	case ctx.Err() != nil:
		return noshow.Report{}, pastDeadline()
	case err != nil:
		return noshow.Report{}, cannotScan(asked.root, err)
	}
	return report, nil
}

// openRoot refuses a root that cannot be listed, for which noshow would return a report of nothing.
func openRoot(root string) (*nofollow.FS, error) {
	repository, err := nofollow.Open(root)
	if err != nil {
		return nil, err
	}
	if _, err := fs.ReadDir(repository, "."); err != nil {
		_ = repository.Close()
		return nil, err
	}
	return repository, nil
}
