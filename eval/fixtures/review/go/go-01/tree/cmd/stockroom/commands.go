package main

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	"example.com/stockroom/internal/adapter/localdir"
	"example.com/stockroom/internal/app"
	"example.com/stockroom/internal/domain"
)

func fetch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := newFlags("fetch", stderr)
	server := serverFlag(fs)
	out := fs.String("out", "", "new `file` to write")
	names, err := operands(fs, args, "bucket", "key")
	if err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("%w: --out is required", errUsage)
	}
	client, err := openStore(*server)
	if err != nil {
		return err
	}
	size, err := app.Fetcher{Objects: client, Files: localdir.Files{}}.Fetch(ctx, names[0], names[1], *out)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "%s: %d bytes\n", *out, size)
	return err
}

func report(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	names, err := operands(newFlags("report", stderr), args, "dir")
	if err != nil {
		return err
	}
	summary, err := app.Report(ctx, localdir.Dir(names[0]))
	if err != nil {
		return err
	}
	return writeSummary(stdout, summary)
}

func writeSummary(w io.Writer, s domain.Summary) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(table, "extension\tfiles\tbytes\t")
	for _, g := range s.Groups {
		ext := g.Extension
		if ext == "" {
			ext = "(none)"
		}
		fmt.Fprintf(table, "%s\t%d\t%d\t\n", ext, g.Files, g.Bytes)
	}
	fmt.Fprintf(table, "total\t%d\t%d\t\n", s.Files, s.Bytes)
	return table.Flush()
}
