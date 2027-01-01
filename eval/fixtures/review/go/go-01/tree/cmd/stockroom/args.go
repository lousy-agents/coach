package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/stockroom/internal/adapter/store"
)

func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("stockroom "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

// operands parses args and returns exactly the named operands. Flags may stand
// before, between and after them; everything after "--" is an operand.
func operands(fs *flag.FlagSet, args []string, names ...string) ([]string, error) {
	var found []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, fmt.Errorf("%w: %w", errUsage, err)
		}
		rest := fs.Args()
		consumed := len(args) - len(rest)
		if len(rest) == 0 || consumed > 0 && args[consumed-1] == "--" {
			found = append(found, rest...)
			break
		}
		found = append(found, rest[0])
		args = rest[1:]
	}
	if len(found) != len(names) {
		return nil, fmt.Errorf("%w: want %d operands %v, got %d", errUsage, len(names), names, len(found))
	}
	return found, nil
}

func serverFlag(fs *flag.FlagSet) *string {
	return fs.String("server", os.Getenv("STOCKROOM_URL"), "`address` of the object store")
}

func openStore(address string) (*store.Client, error) {
	client, err := store.New(address, os.Getenv("STOCKROOM_TOKEN"), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errUsage, err)
	}
	return client, nil
}
