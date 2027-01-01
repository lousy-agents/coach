// Command birdcount sums up winter counts of water birds.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"example.com/birdcount/internal/checklist"
)

var errUsage = errors.New("usage: birdcount species|sites|export [OPTIONS] DIR [FILE]")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "birdcount:", err)
	if errors.Is(err, errUsage) {
		os.Exit(2)
	}
	os.Exit(1)
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "species":
		return listSpecies(ctx, args[1:], out)
	case "sites":
		return listSites(ctx, args[1:], out)
	case "export":
		return export(ctx, args[1:])
	}
	return fmt.Errorf("unknown command %q; %w", args[0], errUsage)
}

// parseArgs reads the options of a command that needs n other arguments.
func parseArgs(flags *flag.FlagSet, args []string, n int) error {
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%s: %w; %w", flags.Name(), err, errUsage)
	}
	if flags.NArg() != n {
		return fmt.Errorf("%s: wrong number of arguments; %w", flags.Name(), errUsage)
	}
	return nil
}

func scan(ctx context.Context, dir string, visit func(checklist.List) error) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", dir)
	}
	return checklist.Scan(ctx, os.DirFS(dir), visit)
}

func sameName(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), b)
}
