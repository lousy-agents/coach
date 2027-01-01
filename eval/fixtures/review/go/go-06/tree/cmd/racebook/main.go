// Command racebook makes the results of a road race.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"example.com/racebook/internal/race"
	"example.com/racebook/internal/sheet"
	"example.com/racebook/internal/timing"
)

var errUsage = errors.New("usage: racebook results|winners|runner|missing [OPTIONS] DIR [BIB]")

func main() {
	text, err := run(os.Args[1:])
	if err == nil {
		_, err = io.WriteString(os.Stdout, text)
	}
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "racebook:", err)
	if errors.Is(err, errUsage) {
		os.Exit(2)
	}
	os.Exit(1)
}

// run executes a command and returns what to print.
func run(args []string) (string, error) {
	if len(args) == 0 {
		return "", errUsage
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	switch args[0] {
	case "results":
		return results(flags, args[1:])
	case "winners":
		return winners(flags, args[1:])
	case "runner":
		return runner(flags, args[1:])
	case "missing":
		return missing(flags, args[1:])
	}
	return "", fmt.Errorf("unknown command %q; %w", args[0], errUsage)
}

// load parses the command line, which ends with a folder and some other
// arguments, and reads the race in the folder.
func load(flags *flag.FlagSet, args []string, others int) (*race.Race, error) {
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("%w; %w", err, errUsage)
	}
	if flags.NArg() != 1+others {
		return nil, fmt.Errorf("%s: wrong number of arguments; %w", flags.Name(), errUsage)
	}
	return timing.Load(os.DirFS(flags.Arg(0)))
}

func results(flags *flag.FlagSet, args []string) (string, error) {
	category := flags.String("category", "", "only runners of this category")
	r, err := load(flags, args, 0)
	if err != nil {
		return "", err
	}
	finishers := r.Finishers(func(runner race.Runner) bool {
		return *category == "" || strings.EqualFold(runner.Category, *category)
	})
	return sheet.Results(finishers), nil
}

func winners(flags *flag.FlagSet, args []string) (string, error) {
	r, err := load(flags, args, 0)
	if err != nil {
		return "", err
	}
	return sheet.Winners(r.Winners()), nil
}

func runner(flags *flag.FlagSet, args []string) (string, error) {
	r, err := load(flags, args, 1)
	if err != nil {
		return "", err
	}
	bib, err := strconv.Atoi(flags.Arg(1))
	if err != nil {
		return "", fmt.Errorf("%q is not a bib; %w", flags.Arg(1), errUsage)
	}
	for _, result := range r.Results {
		if result.Runner.Bib == bib {
			return sheet.Runner(r.Course, result), nil
		}
	}
	return "", fmt.Errorf("nobody has bib %d", bib)
}

func missing(flags *flag.FlagSet, args []string) (string, error) {
	r, err := load(flags, args, 0)
	if err != nil {
		return "", err
	}
	return sheet.Missing(r.Course, r.Results), nil
}
