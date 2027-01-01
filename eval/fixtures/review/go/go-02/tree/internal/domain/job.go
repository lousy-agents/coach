// Package domain describes maintenance jobs and how they end.
package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Job is a named program with its arguments. Command[0] is the program.
type Job struct {
	Name    string
	Command []string
}

// Validate checks a job on its own, not against the others in its file.
func (j Job) Validate() error {
	if j.Name == "" {
		return errors.New("job has no name")
	}
	if i := strings.IndexFunc(j.Name, notInName); i >= 0 {
		return fmt.Errorf("job name %q: only letters, digits, '-', '_' and '.' are allowed", j.Name)
	}
	if len(j.Command) == 0 || j.Command[0] == "" {
		return fmt.Errorf("job %q names no program", j.Name)
	}
	return nil
}

func notInName(r rune) bool {
	letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	return !letter && (r < '0' || r > '9') && !strings.ContainsRune("-_.", r)
}

// Select returns the jobs with the given names, in the order of jobs. No names
// select every job.
func Select(jobs []Job, names []string) ([]Job, error) {
	if len(names) == 0 {
		return slices.Clone(jobs), nil
	}
	var chosen []Job
	for _, job := range jobs {
		if slices.Contains(names, job.Name) {
			chosen = append(chosen, job)
		}
	}
	for _, name := range names {
		if !slices.ContainsFunc(chosen, func(j Job) bool { return j.Name == name }) {
			return nil, fmt.Errorf("no job is named %q", name)
		}
	}
	return chosen, nil
}
