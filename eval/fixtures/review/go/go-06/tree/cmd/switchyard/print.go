package main

import (
	"fmt"
	"io"
	"strings"

	"example.com/switchyard/internal/domain"
)

// printJobs writes one job per line with tabs between the fields.
func printJobs(w io.Writer, jobs []domain.Job) error {
	var out strings.Builder
	for _, job := range jobs {
		fmt.Fprintf(&out, "%d\t%s\t%s\t%s\t%s\n", job.ID, job.State, job.Source, job.Target, job.LastError)
	}
	_, err := io.WriteString(w, out.String())
	return err
}

func printCounts(w io.Writer, counts map[domain.State]int) error {
	states := []domain.State{domain.Waiting, domain.Done}
	parts := make([]string, 0, len(states))
	for _, state := range states {
		parts = append(parts, fmt.Sprintf("%s %d", state, counts[state]))
	}
	_, err := fmt.Fprintln(w, strings.Join(parts, ", "))
	return err
}
