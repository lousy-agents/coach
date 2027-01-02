// Package command runs the commands of choirlib.
package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"example.com/choirlib/internal/library"
	"example.com/choirlib/internal/storage"
)

const lockWait = 5 * time.Second

// errUsage marks errors in the way the program was called.
var errUsage = errors.New("see README.md for the commands")

// App is the program with its surroundings.
type App struct {
	Out, Err io.Writer
	Now      func() time.Time

	file  *storage.File
	today library.Day
}

// Run executes one command and returns the exit code.
func (a *App) Run(args []string) int {
	err := a.run(args)
	if err == nil {
		return 0
	}
	code := 1
	if errors.Is(err, errUsage) {
		code = 2
	}
	// Nothing is left to do if even the message cannot be written.
	_, _ = fmt.Fprintln(a.Err, "choirlib:", err)
	return code
}

func (a *App) run(args []string) error {
	flags := newFlags("choirlib")
	path := flags.String("data", "choir-library.json", "library file")
	today := flags.String("today", "", "date to use as today")
	if err := parse(flags, args, 1, -1); err != nil {
		return err
	}
	a.today = library.DayOf(a.Now())
	if *today != "" {
		day, err := library.ParseDay(*today)
		if err != nil {
			return usage("%v", err)
		}
		a.today = day
	}
	a.file = storage.Open(*path, lockWait)

	name, rest := flags.Arg(0), flags.Args()[1:]
	commands := map[string]func([]string) error{
		"add":    a.add,
		"list":   a.list,
		"lend":   a.lend,
		"return": a.takeBack,
		"loans":  a.loans,
	}
	command, ok := commands[name]
	if !ok {
		return usage("unknown command %q", name)
	}
	return command(rest)
}

func newFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// parse reads the flags and checks the number of other arguments. A negative
// most means that there is no upper limit.
func parse(flags *flag.FlagSet, args []string, least, most int) error {
	if err := flags.Parse(args); err != nil {
		return usage("%s: %v", flags.Name(), err)
	}
	if n := flags.NArg(); n < least || most >= 0 && n > most {
		return usage("%s: wrong number of arguments", flags.Name())
	}
	return nil
}

func usage(format string, args ...any) error {
	return fmt.Errorf("%s; %w", fmt.Sprintf(format, args...), errUsage)
}

func (a *App) print(text string) error {
	_, err := io.WriteString(a.Out, text)
	return err
}
