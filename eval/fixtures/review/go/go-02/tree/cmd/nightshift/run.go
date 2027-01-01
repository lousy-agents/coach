package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"example.com/nightshift/internal/adapter/jobsfile"
	"example.com/nightshift/internal/adapter/process"
	"example.com/nightshift/internal/app"
	"example.com/nightshift/internal/domain"
)

func runJobs(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	only := flags.String("only", "", "comma-separated names of the jobs to run")
	path, err := parseFile(flags, args)
	if err != nil {
		return err
	}
	jobs, err := loadJobs(path, *only)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shift := app.Shift{Launcher: process.Launcher{}, Reporter: terminal{stdout, stderr}}
	unsuccessful, err := shift.Run(ctx, jobs)
	if err != nil {
		return err
	}
	if unsuccessful > 0 {
		return fmt.Errorf("%d of %d %w", unsuccessful, len(jobs), errJobsFailed)
	}
	return nil
}

func loadJobs(path, only string) ([]domain.Job, error) {
	jobs, err := jobsfile.Load(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errJobsFile, err)
	}
	var names []string
	if only != "" {
		names = strings.Split(only, ",")
	}
	jobs, err = domain.Select(jobs, names)
	if err != nil {
		return nil, fmt.Errorf("%w: --only: %w", errUsage, err)
	}
	return jobs, nil
}
