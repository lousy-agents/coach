// Command readingroom indexes a folder of documents and searches the index.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"example.com/readingroom/internal/adapter/catalog"
	"example.com/readingroom/internal/app"
)

const (
	codeFailed = 1
	codeUsage  = 2
)

const synopsis = `usage:
  readingroom index  --out FILE [--max-bytes N] FOLDER [NAME...]
  readingroom search --index FILE WORD...
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return misuse(stderr, errors.New("no command given"))
	}
	switch args[0] {
	case "index":
		return index(args[1:], stdout, stderr)
	case "search":
		return search(args[1:], stdout, stderr)
	default:
		return misuse(stderr, fmt.Errorf("unknown command %q", args[0]))
	}
}

func misuse(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "readingroom: %v\n%s", err, synopsis)
	return codeUsage
}

func failure(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "readingroom: %v\n", err)
	return codeFailed
}

func quietFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

func search(args []string, stdout, stderr io.Writer) int {
	flags := quietFlags("search")
	path := flags.String("index", "", "index file")
	if err := flags.Parse(args); err != nil {
		return misuse(stderr, err)
	}
	if *path == "" || flags.NArg() == 0 {
		return misuse(stderr, errors.New("search needs --index and at least one word"))
	}
	hits, err := app.Search(catalog.File{Path: *path}, strings.Join(flags.Args(), " "))
	if err != nil {
		return failure(stderr, err)
	}
	var out strings.Builder
	for _, hit := range hits {
		fmt.Fprintln(&out, hit.Path)
	}
	if _, err := io.WriteString(stdout, out.String()); err != nil {
		return failure(stderr, err)
	}
	return 0
}
