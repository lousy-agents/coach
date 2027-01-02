package main

import (
	"context"
	"io/fs"

	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/deadline"
	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/nofollow"
	"github.com/lousy-agents/coach/pkg/noshow"
)

// repository is the scanned folder as scan reads it.
type repository interface {
	fs.ReadLinkFS
	Close() error
}

type opener func(root string) (repository, error)

func openOnDisk(root string) (repository, error) {
	opened, err := nofollow.Open(root)
	if err != nil {
		return nil, err
	}
	return opened, nil
}

// scan runs noshow over the request's root. The deadline also ends a call to the file system that never returns, which
// noshow itself waits for.
func scan(ctx context.Context, asked request, open opener) (noshow.Report, *failure) {
	report, err := deadline.Within(ctx, func() (noshow.Report, error) {
		scanned, err := openListable(asked.root, open)
		if err != nil {
			return noshow.Report{}, err
		}
		defer scanned.Close()
		return noshow.Run(ctx, noshow.Input{FS: scanned, Ignore: asked.ignore, Limits: asked.limits, ListFiles: true})
	})
	switch {
	case ctx.Err() != nil:
		return noshow.Report{}, pastDeadline()
	case err != nil:
		return noshow.Report{}, cannotScan(asked.root, err)
	}
	return report, nil
}

// openListable refuses a root that cannot be listed, for which noshow would return a report of nothing.
func openListable(root string, open opener) (repository, error) {
	opened, err := open(root)
	if err != nil {
		return nil, err
	}
	if _, err := fs.ReadDir(opened, "."); err != nil {
		_ = opened.Close()
		return nil, err
	}
	return opened, nil
}
