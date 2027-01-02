// Command kilnbook follows the pieces of a shared pottery studio.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/kilnbook/internal/journal"
	"example.com/kilnbook/internal/studio"
)

var errUsage = errors.New("usage: kilnbook [-studio DIR] -as MEMBER add|list|move|remove [ARGUMENTS]")

func main() {
	err := run(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "kilnbook:", err)
	switch {
	case errors.Is(err, errUsage):
		os.Exit(2)
	case errors.Is(err, studio.ErrNotAllowed):
		os.Exit(3)
	}
	os.Exit(1)
}

func run(args []string, out io.Writer) (err error) {
	flags := flag.NewFlagSet("kilnbook", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("studio", ".", "folder of the studio")
	member := flags.String("as", "", "who you are")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w; %w", err, errUsage)
	}
	if *member == "" || flags.NArg() == 0 {
		return errUsage
	}
	root, err := os.OpenRoot(*dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	folder := journal.In(root)
	members, err := folder.Members()
	if err != nil {
		return err
	}
	desk, err := studio.New(members, folder, time.Now).Desk(*member)
	if err != nil {
		return err
	}
	command, ok := commands[flags.Arg(0)]
	if !ok {
		return fmt.Errorf("unknown command %q; %w", flags.Arg(0), errUsage)
	}
	text, err := command(desk, flags.Args()[1:])
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, text)
	return err
}
