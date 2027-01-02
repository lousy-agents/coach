// Command cellar keeps the stock list of a wine cellar.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/cellar/internal/adapter/stockfile"
	"example.com/cellar/internal/app"
	"example.com/cellar/internal/domain"
)

const (
	exitOK      = 0
	exitRefused = 1
	exitTrouble = 2
)

const usage = `usage: cellar [--file cellar.json] <command>

commands:
  stock [--shelf CODE]      print the wines
  take [--count N] <sku>    take bottles out
`

var errUsage = errors.New("wrong usage")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("cellar", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	path := flags.String("file", "cellar.json", "stock file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitTrouble
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return exitTrouble
	}

	c := commands{
		cellar: app.NewCellar(stockfile.New(*path)),
		stdout: stdout,
		stderr: stderr,
	}
	err := c.dispatch(flags.Arg(0), flags.Args()[1:])
	if err != nil {
		fmt.Fprintf(stderr, "cellar: %v\n", err)
	}
	return exitCode(err)
}

func exitCode(err error) int {
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, domain.ErrUnknownWine),
		errors.Is(err, domain.ErrNotEnoughBottles),
		errors.Is(err, domain.ErrUnknownShelf):
		return exitRefused
	default:
		return exitTrouble
	}
}
