// Package domain holds the job and the rules that need no clock, disk or process.
package domain

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var (
	ErrInvalidJob = errors.New("invalid job")
	ErrUnknownJob = errors.New("unknown job")
	ErrNotWaiting = errors.New("job is not waiting")
)

type State string

const (
	Waiting State = "waiting"
	Done    State = "done"
)

// Known reports whether s is a state that this version understands.
func (s State) Known() bool {
	return s == Waiting || s == Done
}

// Job is one image to convert.
type Job struct {
	ID         int       `json:"id"`
	Source     string    `json:"source"`
	Target     string    `json:"target"`
	State      State     `json:"state"`
	CreatedAt  time.Time `json:"created_at"`
	FinishedAt time.Time `json:"finished_at,omitzero"`
	LastError  string    `json:"last_error,omitempty"`
}

// Snapshot is everything needed to rebuild a queue.
type Snapshot struct {
	NextID int   `json:"next_id"`
	Jobs   []Job `json:"jobs"`
}

var targetFormats = []string{".avif", ".gif", ".jpeg", ".jpg", ".png", ".webp"}

// NewJob checks a request for a conversion and returns it as a waiting job.
func NewJob(id int, source, target string, at time.Time) (Job, error) {
	for _, path := range []string{source, target} {
		if strings.TrimSpace(path) == "" {
			return Job{}, fmt.Errorf("%w: a path is empty", ErrInvalidJob)
		}
		// The paths become arguments of the tool, which must not see an option.
		if strings.HasPrefix(path, "-") {
			return Job{}, fmt.Errorf("%w: path %q starts with a dash", ErrInvalidJob, path)
		}
	}
	ext := strings.ToLower(filepath.Ext(target))
	if !slices.Contains(targetFormats, ext) {
		return Job{}, fmt.Errorf("%w: cannot convert to %q, want one of %s",
			ErrInvalidJob, ext, strings.Join(targetFormats, " "))
	}
	return Job{ID: id, Source: source, Target: target, State: Waiting, CreatedAt: at}, nil
}

// CompareAge orders jobs from the oldest to the newest.
func CompareAge(a, b Job) int {
	return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.ID, b.ID))
}
