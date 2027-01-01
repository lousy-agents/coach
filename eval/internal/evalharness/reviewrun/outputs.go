package reviewrun

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// readOutputs reads what the image's programs wrote while the agent worked: the findings list, Coach's own runs, and
// the tree as the hook first saw it.
func (r *stepRun) readOutputs(ctx context.Context, box Box, plan process, finished *reviewrecords.Process) error {
	files, err := outputFiles(ctx, box)
	if err != nil {
		return err
	}
	if plan.role == "review" || plan.role == "review_and_act" {
		if r.record.Findings, err = readFindings(files, finished.EndedAt); err != nil {
			return err
		}
	}
	runs, err := readCoachRuns(files[path.Base(coachRunsFile)])
	if err != nil {
		return err
	}
	finished.CoachRuns = append(finished.CoachRuns, runs...)
	if state, saved := files[path.Base(hookTreeFile)]; saved && plan.role == "author" {
		tree, err := parseTree(string(state), "review")
		if err != nil {
			return err
		}
		r.record.Trees = append(r.record.Trees, tree)
	}
	return nil
}

func outputFiles(ctx context.Context, box Box) (map[string][]byte, error) {
	files := map[string][]byte{}
	archive, err := box.Get(ctx, outputDir)
	if errors.Is(err, fs.ErrNotExist) {
		return files, nil
	}
	if err != nil {
		return nil, err
	}
	reader := tar.NewReader(bytes.NewReader(archive))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if files[path.Base(header.Name)], err = io.ReadAll(reader); err != nil {
			return nil, err
		}
	}
}

// readFindings dates each line of the reviewer's file by the watcher's log, whose lines are "<time> <lines so far>". A
// line that the watcher did not see before the process ended was written at the end.
func readFindings(files map[string][]byte, ended time.Time) (reviewrecords.Measured[[]reviewrecords.Finding], error) {
	data, written := files[path.Base(findingsFile)]
	if !written {
		return reviewrecords.Unknown[[]reviewrecords.Finding]("no_list_written"), nil
	}
	var times []time.Time
	for entry := range strings.Lines(string(files[path.Base(lineTimesFile)])) {
		var stamp string
		var lines int
		if _, err := fmt.Sscan(entry, &stamp, &lines); err != nil {
			return reviewrecords.Measured[[]reviewrecords.Finding]{}, fmt.Errorf("the findings watcher's log: %w", err)
		}
		at, err := time.Parse(time.RFC3339, stamp)
		if err != nil {
			return reviewrecords.Measured[[]reviewrecords.Finding]{}, err
		}
		for len(times) < lines {
			times = append(times, at.UTC())
		}
	}
	findings := []reviewrecords.Finding{}
	line := 0
	for text := range strings.Lines(strings.ToValidUTF8(string(data), "\uFFFD")) {
		at := ended.UTC()
		if line < len(times) {
			at = times[line]
		}
		line++
		if text = strings.TrimSpace(text); text != "" {
			findings = append(findings, reviewrecords.Finding{At: at, Text: text})
		}
	}
	return reviewrecords.Known(findings), nil
}

type loggedRun struct {
	StartedAt  time.Time `json:"started_at"`
	DurationMS int64     `json:"duration_ms"`
	ExitCode   int64     `json:"exit_code"`
	Output     string    `json:"output"`
}

func readCoachRuns(data []byte) ([]reviewrecords.CoachRun, error) {
	logged, err := jsonLines[loggedRun](data)
	var runs []reviewrecords.CoachRun
	for _, run := range logged {
		runs = append(runs, reviewrecords.CoachRun{
			Trigger: "agent", StartedAt: run.StartedAt.UTC(), DurationMS: reviewrecords.Known(run.DurationMS),
			ExitCode: reviewrecords.Known(run.ExitCode), Output: run.Output,
		})
	}
	return runs, err
}

func jsonLines[T any](data []byte) ([]T, error) {
	values := []T{}
	for line := range strings.Lines(string(data)) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var value T
		if err := json.Unmarshal([]byte(line), &value); err != nil {
			return nil, fmt.Errorf("a line written by the harness's own program is not JSON: %w", err)
		}
		values = append(values, value)
	}
	return values, nil
}

func sortedKeys[V any](values map[string]V) []string {
	return slices.Sorted(maps.Keys(values))
}
