// Command ledgerline checks a folder of invoices.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/ledgerline/internal/adapter/folder"
	"example.com/ledgerline/internal/adapter/report"
	"example.com/ledgerline/internal/app"
	"example.com/ledgerline/internal/domain"
)

const (
	exitClean  = 0
	exitFailed = 1
	exitUsage  = 2
	exitErrors = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("ledgerline", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: ledgerline [flags] FOLDER")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return exitClean
	} else if err != nil {
		return exitUsage
	}
	if flags.NArg() != 1 {
		fmt.Fprintf(stderr, "ledgerline: need one folder, got %d arguments\n", flags.NArg())
		flags.Usage()
		return exitUsage
	}
	status, err := audit(flags.Arg(0), stdout)
	if err != nil {
		fmt.Fprintf(stderr, "ledgerline: %v\n", err)
	}
	return status
}

// audit checks the folder at path and returns the exit status.
func audit(path string, stdout io.Writer) (int, error) {
	findings, err := app.NewAuditor(folder.Source{}).Audit(path)
	if err != nil {
		return exitFailed, err
	}
	if err := report.WriteText(stdout, findings); err != nil {
		return exitFailed, fmt.Errorf("write the report: %w", err)
	}
	if findings.Count(domain.SeverityError) > 0 {
		return exitErrors, nil
	}
	return exitClean, nil
}
