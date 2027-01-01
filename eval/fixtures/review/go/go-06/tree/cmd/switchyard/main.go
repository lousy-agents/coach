// Command switchyard keeps a queue of image conversions and works through it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/switchyard/internal/adapter/converter"
	"example.com/switchyard/internal/adapter/statefile"
	"example.com/switchyard/internal/app"
)

const (
	exitFailed = 1
	exitUsage  = 2
)

const usage = `usage: switchyard <command> [flags]

  add      --state FILE SOURCE TARGET   put a conversion in the queue
  list     --state FILE                 show the jobs, oldest first
  run-once --state FILE --tool PROGRAM  try every waiting job one time
`

// errUsage marks a command line that cannot be followed.
var errUsage = errors.New("usage")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	commands := map[string]func([]string, io.Writer) error{
		"add":      runAdd,
		"list":     runList,
		"run-once": runOnce,
	}
	if len(args) == 0 || commands[args[0]] == nil {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	err := commands[args[0]](args[1:], stdout)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprintf(stderr, "switchyard %s: %v\n%s", args[0], err, usage)
		return exitUsage
	default:
		fmt.Fprintf(stderr, "switchyard %s: %v\n", args[0], err)
		return exitFailed
	}
}

// parse reads the flags and checks that a state file and exactly rest
// arguments are left.
func parse(fs *flag.FlagSet, args []string, rest int) (state string, err error) {
	fs.SetOutput(io.Discard)
	fs.StringVar(&state, "state", "", "state file")
	if err := fs.Parse(args); err != nil {
		return "", fmt.Errorf("%w: %w", errUsage, err)
	}
	if state == "" {
		return "", fmt.Errorf("%w: --state is required", errUsage)
	}
	if fs.NArg() != rest {
		return "", fmt.Errorf("%w: got %d arguments, want %d", errUsage, fs.NArg(), rest)
	}
	return state, nil
}

// withQueue opens the state file, hands the queue to use and closes the file.
func withQueue(state string, use func(*app.Queue, *statefile.Store) error) (err error) {
	store, err := statefile.Open(state)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	snap, err := store.Load()
	if err != nil {
		return err
	}
	queue, err := app.NewQueue(time.Now, snap)
	if err != nil {
		return err
	}
	return use(queue, store)
}

func runAdd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	state, err := parse(fs, args, 2)
	if err != nil {
		return err
	}
	return withQueue(state, func(q *app.Queue, store *statefile.Store) error {
		job, err := q.Add(fs.Arg(0), fs.Arg(1))
		if err != nil {
			return err
		}
		if err := store.Save(q.Snapshot()); err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, job.ID)
		return err
	})
}

func runList(args []string, stdout io.Writer) error {
	state, err := parse(flag.NewFlagSet("list", flag.ContinueOnError), args, 0)
	if err != nil {
		return err
	}
	snap, err := statefile.Read(state)
	if err != nil {
		return err
	}
	return printJobs(stdout, snap.Jobs)
}

func runOnce(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("run-once", flag.ContinueOnError)
	program := fs.String("tool", "", "conversion program")
	state, err := parse(fs, args, 0)
	if err != nil {
		return err
	}
	tool, err := converter.Find(*program)
	if err != nil {
		return err
	}
	return withQueue(state, func(q *app.Queue, store *statefile.Store) error {
		failed, err := app.RunOnce(context.Background(), q, tool, store)
		if err != nil {
			return err
		}
		if err := printCounts(stdout, q.Counts()); err != nil {
			return err
		}
		if failed > 0 {
			return fmt.Errorf("%d conversions failed", failed)
		}
		return nil
	})
}
