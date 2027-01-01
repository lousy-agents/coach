// Package converter runs an external program that converts images.
package converter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Tool converts by calling `path source target`.
type Tool struct {
	path string
}

// Find looks the tool up in PATH, unless the name has a slash.
func Find(name string) (*Tool, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("find conversion tool: %w", err)
	}
	return &Tool{path: path}, nil
}

// Convert lets the tool write beside the target and moves the result into
// place, so that target is never a half-written image.
func (t *Tool) Convert(ctx context.Context, source, target string) (err error) {
	draft, err := os.CreateTemp(filepath.Dir(target), ".switchyard-*"+filepath.Ext(target))
	if err != nil {
		return fmt.Errorf("target: %w", err)
	}
	defer func() {
		if rmErr := os.Remove(draft.Name()); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
			err = errors.Join(err, rmErr)
		}
	}()
	if err := draft.Close(); err != nil {
		return fmt.Errorf("target: %w", err)
	}
	if err := t.call(ctx, source, draft.Name()); err != nil {
		return err
	}
	if info, err := os.Stat(draft.Name()); err != nil {
		return fmt.Errorf("result: %w", err)
	} else if info.Size() == 0 {
		return fmt.Errorf("%s wrote no image for %s", filepath.Base(t.path), source)
	}
	return os.Rename(draft.Name(), target)
}

func (t *Tool) call(ctx context.Context, source, target string) error {
	var complaint bytes.Buffer
	cmd := exec.CommandContext(ctx, t.path, source, target)
	cmd.Stderr = &complaint
	// A child of the tool can keep stderr open after the tool was killed.
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	if err == nil {
		return nil
	}
	text := strings.Join(strings.Fields(complaint.String()), " ")
	return fmt.Errorf("%s: %w: %s", filepath.Base(t.path), err, text)
}
