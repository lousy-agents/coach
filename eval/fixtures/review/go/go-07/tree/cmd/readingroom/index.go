package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"example.com/readingroom/internal/adapter/catalog"
	"example.com/readingroom/internal/adapter/folder"
	"example.com/readingroom/internal/app"
)

func index(args []string, stdout, stderr io.Writer) int {
	flags := quietFlags("index")
	out := flags.String("out", "", "index file")
	limit := flags.Int64("max-bytes", folder.DefaultLimit, "largest file that is read")
	if err := flags.Parse(args); err != nil {
		return misuse(stderr, err)
	}
	if *out == "" || flags.NArg() == 0 {
		return misuse(stderr, errors.New("index needs --out and a folder"))
	}
	if *limit < 1 {
		return misuse(stderr, fmt.Errorf("--max-bytes must be positive, got %d", *limit))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	summary, err := build(ctx, flags.Arg(0), *limit, *out, flags.Args()[1:])
	if err != nil {
		return failure(stderr, err)
	}
	if err := printSummary(stdout, summary); err != nil {
		return failure(stderr, err)
	}
	return 0
}

func build(ctx context.Context, dir string, limit int64, out string, names []string) (summary app.Summary, err error) {
	reader, err := folder.Open(dir, limit)
	if err != nil {
		return app.Summary{}, err
	}
	defer func() { err = errors.Join(err, reader.Close()) }()
	indexer := app.Indexer{Source: reader, Catalog: catalog.File{Path: out}}
	return indexer.Run(ctx, names)
}

func printSummary(w io.Writer, summary app.Summary) error {
	var out strings.Builder
	for _, name := range summary.Missing {
		fmt.Fprintf(&out, "missing: %s\n", name)
	}
	fmt.Fprintf(&out, "indexed %d files, %d words\n", summary.Indexed, summary.Words)
	_, err := io.WriteString(w, out.String())
	return err
}
