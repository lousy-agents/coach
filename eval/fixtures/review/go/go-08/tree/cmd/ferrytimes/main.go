// Command ferrytimes compares two timetables and prints what changed.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/ferrytimes/internal/adapter/csvtable"
	"example.com/ferrytimes/internal/adapter/history"
	"example.com/ferrytimes/internal/app"
)

const (
	statusOK     = 0
	statusFailed = 1
	statusUsage  = 2
)

const usageText = `usage: ferrytimes [flags] OLD.csv NEW.csv

  --history DIR   keep the comparison as a file in DIR
`

type options struct {
	history  string
	old, new string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "ferrytimes: %v\n%s", err, usageText)
		return statusUsage
	}
	if err := compare(opts, stdout); err != nil {
		fmt.Fprintf(stderr, "ferrytimes: %v\n", err)
		return statusFailed
	}
	return statusOK
}

func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("ferrytimes", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.history, "history", "", "")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 2 {
		return options{}, errors.New("give the old and the new timetable, after the flags")
	}
	opts.old, opts.new = flags.Arg(0), flags.Arg(1)
	return opts, nil
}

func compare(opts options, stdout io.Writer) error {
	comparison := app.Comparison{Tables: csvtable.Files{}}
	if opts.history != "" {
		comparison.History = history.History{Dir: opts.history, Now: time.Now}
	}
	changes, err := comparison.Run(opts.old, opts.new)
	if err != nil {
		return err
	}
	return printChanges(stdout, changes)
}
