// Command canteen helps the cook of a school kitchen.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"time"

	"example.com/canteen/internal/files"
	"example.com/canteen/internal/output"
	"example.com/canteen/internal/plan"
)

const maxPortions = 10_000

type usageError string

func (e usageError) Error() string { return string(e) }

func main() {
	err := run(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "canteen:", err)
	var usage usageError
	if errors.As(err, &usage) {
		os.Exit(2)
	}
	os.Exit(1)
}

func run(args []string, out io.Writer) error {
	if len(args) < 2 {
		return usageError("usage: canteen recipes|cook|menu DIR [ARGUMENTS]")
	}
	command, kitchen, rest := args[0], os.DirFS(args[1]), args[2:]
	switch {
	case command == "recipes" && len(rest) == 0:
		book, err := files.Recipes(kitchen)
		if err != nil {
			return err
		}
		return output.Recipes(out, book)
	case command == "cook" && len(rest) == 2:
		return cook(out, kitchen, rest[0], rest[1])
	case command == "menu" && len(rest) == 2:
		return menu(out, kitchen, rest[0], rest[1])
	}
	return usageError(fmt.Sprintf("unknown command or wrong number of arguments: %s", command))
}

func cook(out io.Writer, kitchen fs.FS, name, portions string) error {
	n, err := strconv.ParseInt(portions, 10, 64)
	if err != nil || n < 1 || n > maxPortions {
		return usageError(fmt.Sprintf("%q is not a number of portions", portions))
	}
	book, err := files.Recipes(kitchen)
	if err != nil {
		return err
	}
	recipe, ok := book[name]
	if !ok {
		return fmt.Errorf("there is no recipe %q", name)
	}
	return output.Recipe(out, recipe.For(n), n)
}

func menu(out io.Writer, kitchen fs.FS, from, to string) error {
	first, last, err := parseDates(from, to)
	if err != nil {
		return err
	}
	p, err := loadPlan(kitchen)
	if err != nil {
		return err
	}
	return output.Menu(out, p.Between(first, last))
}

func parseDates(from, to string) (first, last time.Time, err error) {
	if first, err = time.Parse(time.DateOnly, from); err != nil {
		return first, last, usageError(fmt.Sprintf("%q is not a date like 2026-05-04", from))
	}
	if last, err = time.Parse(time.DateOnly, to); err != nil {
		return first, last, usageError(fmt.Sprintf("%q is not a date like 2026-05-04", to))
	}
	if last.Before(first) {
		return first, last, usageError(fmt.Sprintf("%s is before %s", to, from))
	}
	return first, last, nil
}

func loadPlan(kitchen fs.FS) (*plan.Plan, error) {
	book, err := files.Recipes(kitchen)
	if err != nil {
		return nil, err
	}
	dishes, err := files.Menu(kitchen)
	if err != nil {
		return nil, err
	}
	guests, err := files.Guests(kitchen)
	if err != nil {
		return nil, err
	}
	return plan.New(book, dishes, guests)
}
