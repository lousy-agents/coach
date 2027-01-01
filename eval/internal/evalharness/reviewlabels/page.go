package reviewlabels

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// around is how many lines of code a labeller sees before and after the place that a finding names.
const around = 12

// pages writes findings as a labeller reads them. The known problems of a task are the same for all its findings.
type pages struct {
	tasks   []reviewtasks.Task
	known   map[string]string
	scratch []string
}

func newPages(tasks []reviewtasks.Task) *pages {
	return &pages{tasks: tasks, known: map[string]string{}}
}

func (p *pages) close() {
	for _, dir := range p.scratch {
		_ = os.RemoveAll(dir)
	}
}

func (p *pages) item(ctx context.Context, id string, chosen candidate) (string, error) {
	i := slices.IndexFunc(p.tasks, func(task reviewtasks.Task) bool { return task.ID == chosen.record.Task.ID })
	known, err := p.knownProblems(ctx, p.tasks[i])
	if err != nil {
		return "", err
	}
	code, err := p.code(ctx, p.tasks[i], chosen)
	if err != nil {
		return "", err
	}
	place := chosen.finding.File
	if place == "" {
		place = "not given in the expected form"
	} else if chosen.finding.Line > 0 {
		place = fmt.Sprintf("%s:%d", place, chosen.finding.Line)
	} else {
		place += ", without a line. Below is the start of the file"
	}
	return fmt.Sprintf("Finding %s\nPlace: %s\nText: %s\n\nThe code around that place:\n%s\n\nThe known problems in that change. In each difference, lines with - are correct and lines with + have the problem:\n\n%s",
		id, place, neutral(chosen.finding.Sentence), code, known), nil
}

// code is the part of the tree that the matching used around the finding's place, with line numbers.
func (p *pages) code(ctx context.Context, task reviewtasks.Task, chosen candidate) (string, error) {
	const nothing = "(there is no such place)"
	path := filepath.FromSlash(chosen.finding.File)
	dir, err := p.matchedTree(ctx, task, chosen.record)
	if err != nil {
		return "", err
	}
	if dir == "" || !filepath.IsLocal(path) {
		return nothing, nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	content, err := root.ReadFile(path)
	if err != nil {
		return nothing, nil
	}
	lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	first, last := max(1, chosen.finding.Line-around), min(len(lines), max(1, chosen.finding.Line)+around)
	shown := []string{}
	for number := first; number <= last; number++ {
		shown = append(shown, fmt.Sprintf("%5d | %s", number, lines[number-1]))
	}
	if len(shown) == 0 {
		return nothing, nil
	}
	return strings.Join(shown, "\n"), nil
}

// matchedTree builds the tree in which the grading looked for the finding: the reviewed one, or else the one at the end.
func (p *pages) matchedTree(ctx context.Context, task reviewtasks.Task, record reviewrecords.Record) (string, error) {
	for _, moment := range []string{"review", "end"} {
		i := slices.IndexFunc(record.Trees, func(tree reviewrecords.Tree) bool { return tree.At == moment })
		if i < 0 {
			continue
		}
		dir, err := p.newDir()
		if err != nil {
			return "", err
		}
		err = task.BuildFrom(ctx, dir, record.Trees[i].Diff)
		if err == nil || !errors.Is(err, reviewtasks.ErrDiffDoesNotApply) {
			return dir, err
		}
	}
	return "", nil
}

func (p *pages) newDir() (string, error) {
	dir, err := os.MkdirTemp("", "review-label-")
	p.scratch = append(p.scratch, dir)
	return dir, err
}

func (p *pages) knownProblems(ctx context.Context, task reviewtasks.Task) (string, error) {
	if known, done := p.known[task.ID]; done {
		return known, nil
	}
	key, err := task.Key()
	if err != nil {
		return "", err
	}
	described := []string{}
	for _, problem := range key.Problems {
		difference, err := p.difference(ctx, task, problem.ID)
		if err != nil {
			return "", err
		}
		site := problem.Sites[0]
		described = append(described, fmt.Sprintf("%s: %s in %s (%s)\n%s", problem.ID, problem.Class, site.Symbol, site.Path, difference))
	}
	p.known[task.ID] = strings.Join(described, "\n")
	return p.known[task.ID], nil
}

// difference is what the problem changed in the correct code.
func (p *pages) difference(ctx context.Context, task reviewtasks.Task, problem string) (string, error) {
	dir, err := p.newDir()
	if err != nil {
		return "", err
	}
	for name, variant := range map[string]reviewtasks.Variant{"correct": {}, "problem": {Problems: []string{problem}}} {
		tree := filepath.Join(dir, name)
		if err := errors.Join(task.Build(ctx, tree, variant), os.RemoveAll(filepath.Join(tree, ".git"))); err != nil {
			return "", err
		}
	}
	return reviewtasks.Diff(ctx, dir, "correct", "problem")
}
