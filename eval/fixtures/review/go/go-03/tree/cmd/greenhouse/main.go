// Command greenhouse plans watering from a settings file.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/greenhouse/internal/adapter/settingsfile"
	"example.com/greenhouse/internal/adapter/textout"
	"example.com/greenhouse/internal/app"
)

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

const usage = `usage:
  greenhouse plan  --settings FILE [--zone NAME]
  greenhouse check --settings FILE
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	command, rest := args[0], args[1:]
	switch command {
	case "plan":
		return runPlan(rest, stdout, stderr)
	case "check":
		return runCheck(rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "greenhouse: unknown command %q\n%s", command, usage)
		return exitUsage
	}
}

func runPlan(args []string, stdout, stderr io.Writer) int {
	flags, path := newFlags("plan", stderr)
	zone := flags.String("zone", "", "plan only the zone with this `name`")
	if err := flags.Parse(args); err != nil {
		return usageStatus(err)
	}
	if err := checkUsage(flags.Args(), *path); err != nil {
		return misused(stderr, "plan", err)
	}
	plan, err := app.NewPlanner(settingsfile.Files{}).Plan(*path, *zone)
	if err != nil {
		return fail(stderr, err)
	}
	if err := textout.Runs(stdout, plan.Site, plan.Runs); err != nil {
		return fail(stderr, err)
	}
	if !plan.OverPump() {
		return exitOK
	}
	if err := textout.PumpWarning(stdout, plan.Peak, plan.PumpLimit); err != nil {
		return fail(stderr, err)
	}
	return exitOK
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	flags, path := newFlags("check", stderr)
	if err := flags.Parse(args); err != nil {
		return usageStatus(err)
	}
	if err := checkUsage(flags.Args(), *path); err != nil {
		return misused(stderr, "check", err)
	}
	zones, err := app.NewChecker(settingsfile.Files{}).Check(*path)
	if err != nil {
		return fail(stderr, err)
	}
	if _, err := fmt.Fprintf(stdout, "%s is in order, zones: %d\n", *path, zones); err != nil {
		return fail(stderr, err)
	}
	return exitOK
}

// newFlags starts the flags of a command with --settings, which all of them need.
func newFlags(command string, stderr io.Writer) (*flag.FlagSet, *string) {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	return flags, flags.String("settings", "", "settings `file` to read")
}

func checkUsage(extra []string, path string) error {
	if len(extra) > 0 {
		return fmt.Errorf("unexpected argument %q", extra[0])
	}
	if path == "" {
		return errors.New("--settings is required")
	}
	return nil
}

func misused(stderr io.Writer, command string, err error) int {
	fmt.Fprintf(stderr, "greenhouse %s: %v\n", command, err)
	return exitUsage
}

func usageStatus(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	return exitUsage
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "greenhouse: %v\n", err)
	return exitFailed
}
