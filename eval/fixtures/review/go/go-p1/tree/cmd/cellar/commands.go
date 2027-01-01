package main

import (
	"flag"
	"fmt"
	"io"

	"example.com/cellar/internal/app"
)

type commands struct {
	cellar *app.Cellar
	stdout io.Writer
	stderr io.Writer
}

func (c commands) dispatch(name string, args []string) error {
	switch name {
	case "stock":
		return c.stock(args)
	case "take":
		return c.take(args)
	default:
		return fmt.Errorf("%w: unknown command %q", errUsage, name)
	}
}

// parse reads the flags of one command and checks how many arguments follow.
func (c commands) parse(flags *flag.FlagSet, args []string, operands int) error {
	flags.SetOutput(c.stderr)
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %s: %w", errUsage, flags.Name(), err)
	}
	if flags.NArg() != operands {
		return fmt.Errorf("%w: %s takes %d arguments, not %d", errUsage, flags.Name(), operands, flags.NArg())
	}
	return nil
}

func (c commands) stock(args []string) error {
	flags := flag.NewFlagSet("stock", flag.ContinueOnError)
	shelf := flags.String("shelf", "", "print one shelf only")
	if err := c.parse(flags, args, 0); err != nil {
		return err
	}
	wines, err := c.cellar.List(*shelf)
	if err != nil {
		return err
	}
	return printWines(c.stdout, wines)
}

func (c commands) take(args []string) error {
	flags := flag.NewFlagSet("take", flag.ContinueOnError)
	count := flags.Int("count", 1, "number of bottles")
	if err := c.parse(flags, args, 1); err != nil {
		return err
	}
	if *count < 1 {
		return fmt.Errorf("%w: --count must be 1 or more", errUsage)
	}
	wine, err := c.cellar.Take(flags.Arg(0), *count)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.stdout, "%s: %d left\n", wine.SKU, wine.Count)
	return err
}
