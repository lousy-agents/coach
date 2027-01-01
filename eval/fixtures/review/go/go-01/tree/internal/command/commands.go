package command

import (
	"fmt"
	"strconv"

	"example.com/choirlib/internal/library"
	"example.com/choirlib/internal/report"
)

const loanDays = 60

func (a *App) add(args []string) error {
	var p library.Piece
	flags := newFlags("add")
	flags.StringVar(&p.Title, "title", "", "title")
	flags.StringVar(&p.Composer, "composer", "", "composer")
	flags.IntVar(&p.Copies, "copies", 0, "number of copies")
	if err := parse(flags, args, 0, 0); err != nil {
		return err
	}
	err := a.file.Update(func(lib *library.Library) (err error) {
		p, err = lib.Add(p)
		return err
	})
	if err != nil {
		return err
	}
	return a.print(p.ID + "\n")
}

func (a *App) list(args []string) error {
	lib, err := a.file.Load()
	if err != nil {
		return err
	}
	return a.print(report.Pieces(lib, lib.Search(args)))
}

func (a *App) lend(args []string) error {
	flags := newFlags("lend")
	if err := parse(flags, args, 3, 3); err != nil {
		return err
	}
	n, err := strconv.Atoi(flags.Arg(2))
	if err != nil {
		return usage("%q is not a number of copies", flags.Arg(2))
	}
	return a.file.Update(func(lib *library.Library) error {
		return lib.Lend(flags.Arg(0), flags.Arg(1), n, a.today.AddDays(loanDays))
	})
}

func (a *App) takeBack(args []string) error {
	flags := newFlags("return")
	if err := parse(flags, args, 2, 2); err != nil {
		return err
	}
	var n int
	err := a.file.Update(func(lib *library.Library) (err error) {
		n, err = lib.Return(flags.Arg(0), flags.Arg(1))
		return err
	})
	if err != nil {
		return err
	}
	return a.print(fmt.Sprintf("%d copies came back\n", n))
}

func (a *App) loans(args []string) error {
	flags := newFlags("loans")
	overdue := flags.Bool("overdue", false, "only what should have come back before today")
	if err := parse(flags, args, 0, 1); err != nil {
		return err
	}
	lib, err := a.file.Load()
	if err != nil {
		return err
	}
	before := library.Day("")
	if *overdue {
		before = a.today
	}
	return a.print(report.Loans(lib, lib.LoansOf(flags.Arg(0), before)))
}
