package latency_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
	"github.com/lousy-agents/coach/pkg/noshow/osfs"
)

// call is one use of noshow on a repository.
type call func(repository fs.FS) (noshow.Report, error)

// fullScan checks the whole repository, as a Stop hook does.
func fullScan(repository fs.FS) (noshow.Report, error) {
	return noshow.Run(context.Background(), noshow.Input{FS: repository})
}

// parallelScan is a full scan that lists folders ahead, as a caller with a very large repository makes it.
func parallelScan(repository fs.FS) (noshow.Report, error) {
	return noshow.Run(context.Background(), noshow.Input{FS: repository, ParallelReads: true})
}

// changedFile checks one file after an edit, as a PostToolUse hook does.
func changedFile(name string) call {
	return func(repository fs.FS) (noshow.Report, error) {
		return noshow.Run(context.Background(), noshow.Input{FS: repository, Paths: []string{name}})
	}
}

// pendingEdit checks one file as an edit will leave it, as a PreToolUse hook does.
func pendingEdit(name, content string) call {
	return func(repository fs.FS) (noshow.Report, error) {
		pending, err := noshow.Overlay(repository, map[string][]byte{name: []byte(content)}, nil)
		if err != nil {
			return noshow.Report{}, err
		}
		return noshow.Run(context.Background(), noshow.Input{FS: pending, Paths: []string{name}})
	}
}

// onDisk makes the call on the repository in dir and opens it anew each time, as a new process does.
func (c call) onDisk(dir string) (noshow.Report, error) {
	repository, err := osfs.Open(dir)
	if err != nil {
		return noshow.Report{}, err
	}
	defer repository.Close()
	return c(repository)
}

// checking is the call, failing when its report is not about the file at path alone.
func (c call) checking(path string) call {
	return func(repository fs.FS) (noshow.Report, error) {
		report, err := c(repository)
		if checked := report.Scope.Paths; err == nil && !slices.Equal(checked, []string{path}) {
			return report, fmt.Errorf("the call checked %s and not %s", strings.Join(checked, ", "), path)
		}
		return report, err
	}
}

// scanning is the call, failing when it is no full scan of a made repository with so many entries. At least two in three
// of them are files.
func (c call) scanning(entries int) call {
	return func(repository fs.FS) (noshow.Report, error) {
		report, err := c(repository)
		if err == nil && (report.Scope.Mode != noshow.ScopeFull || report.Facts.FileCount < entries*2/3) {
			return report, fmt.Errorf("the call checked %d files, too few for %d entries", report.Facts.FileCount, entries)
		}
		return report, err
	}
}

// finding is the call, failing when its report has no finding about subject.
func (c call) finding(subject string) call {
	return func(repository fs.FS) (noshow.Report, error) {
		report, err := c(repository)
		if err == nil && !slices.ContainsFunc(report.Findings, func(f noshow.Finding) bool { return f.Subject.Text == subject }) {
			return report, fmt.Errorf("there is no finding about %s", subject)
		}
		return report, err
	}
}

func (c call) timedOnDisk(dir string) func() error {
	return func() error { return hasChecked(c.onDisk(dir)) }
}

func (c call) timedOn(repository fs.FS) func() error {
	return func() error { return hasChecked(c(repository)) }
}

// hasChecked fails a call that is fast because it did not do its work.
func hasChecked(report noshow.Report, err error) error {
	switch {
	case err != nil:
		return err
	case !report.Complete:
		return fmt.Errorf("the report is not complete: %+v", report.Notices)
	case report.Facts.FileCount == 0:
		return errors.New("the call checked no file")
	}
	return nil
}
