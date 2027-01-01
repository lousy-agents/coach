package main

import (
	"flag"
	"fmt"
	"io"
)

func checkJobs(args []string, stdout io.Writer) error {
	path, err := parseFile(flag.NewFlagSet("check", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	jobs, err := loadJobs(path, "")
	if err != nil {
		return err
	}
	for _, job := range jobs {
		if _, err := fmt.Fprintf(stdout, "%s: %q\n", job.Name, job.Command); err != nil {
			return err
		}
	}
	return nil
}
