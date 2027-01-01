package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"example.com/birdcount/internal/checklist"
	"example.com/birdcount/internal/output"
	"example.com/birdcount/internal/tally"
)

func listSpecies(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("species", flag.ContinueOnError)
	site := flags.String("site", "", "only this site")
	if err := parseArgs(flags, args, 1); err != nil {
		return err
	}
	counts := tally.New()
	err := scan(ctx, flags.Arg(0), func(l checklist.List) error {
		if *site == "" || sameName(*site, l.Site) {
			counts.Add(l)
		}
		return nil
	})
	if err != nil {
		return err
	}
	table := output.NewTable("Species", "Sites", "Birds", "Best site", "Best day")
	for _, s := range counts.Species() {
		table.Row(s.Name, s.Sites, s.Birds, s.BestSite, s.BestDay.Format(time.DateOnly))
	}
	return table.Print(out)
}

func listSites(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("sites", flag.ContinueOnError)
	if err := parseArgs(flags, args, 1); err != nil {
		return err
	}
	counts := tally.New()
	err := scan(ctx, flags.Arg(0), func(l checklist.List) error {
		counts.Add(l)
		return nil
	})
	if err != nil {
		return err
	}
	table := output.NewTable("Site", "Visits", "Species", "First", "Last")
	for _, s := range counts.Sites() {
		table.Row(s.Name, s.Visits, s.Species, s.First.Format(time.DateOnly), s.Last.Format(time.DateOnly))
	}
	return table.Print(out)
}

func export(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	if err := parseArgs(flags, args, 2); err != nil {
		return err
	}
	var mu sync.Mutex
	var lists []checklist.List
	err := scan(ctx, flags.Arg(0), func(l checklist.List) error {
		mu.Lock()
		defer mu.Unlock()
		lists = append(lists, l)
		return nil
	})
	if err != nil {
		return err
	}
	slices.SortFunc(lists, func(a, b checklist.List) int {
		return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.Site, b.Site), cmp.Compare(a.File, b.File))
	})
	table := output.NewTable("date", "site", "observer", "species", "count")
	for _, l := range lists {
		for _, name := range l.Species() {
			table.Row(l.Date.Format(time.DateOnly), l.Site, l.Observer, name, l.Counts[name])
		}
	}
	if err := table.SaveCSV(flags.Arg(1)); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	return nil
}
