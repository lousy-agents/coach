// Command nightshift runs the maintenance jobs that a file names.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/nightshift/internal/app"
)

const usage = `usage:
  nightshift run [--only NAMES] FILE   run the jobs of FILE in order
  nightshift check FILE                check FILE and print its jobs

Each line of FILE is a job: "name: program arguments".

exit codes: 0 every job succeeded, 1 a job did not succeed,
2 wrong command line or jobs file, 3 interrupted
`

var (
	errUsage      = errors.New("wrong command line")
	errJobsFile   = errors.New("jobs file")
	errJobsFailed = errors.New("jobs did not succeed")
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	err := dispatch(args, stdout, stderr)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintln(stderr, "nightshift:", err)
	switch {
	case errors.Is(err, errUsage):
		fmt.Fprint(stderr, usage)
		return 2
	case errors.Is(err, errJobsFile):
		return 2
	case errors.Is(err, app.ErrInterrupted):
		return 3
	}
	return 1
}

func dispatch(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: no command", errUsage)
	}
	switch args[0] {
	case "run":
		return runJobs(args[1:], stdout, stderr)
	case "check":
		return checkJobs(args[1:], stdout)
	case "help", "-h", "--help":
		return flag.ErrHelp
	}
	return fmt.Errorf("%w: unknown command %q", errUsage, args[0])
}

// parseFile parses flags and the one FILE that follows them.
func parseFile(flags *flag.FlagSet, args []string) (string, error) {
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return "", err
		}
		return "", fmt.Errorf("%w: %w", errUsage, err)
	}
	if flags.NArg() != 1 {
		return "", fmt.Errorf("%w: want one FILE after the flags, got %q", errUsage, flags.Args())
	}
	return flags.Arg(0), nil
}
