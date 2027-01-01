package evalfreshclone

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
)

// Exit codes of `coach-eval fresh-clone`.
const (
	FreshCloneComplete    = 0
	FreshCloneInputBad    = 2
	FreshCloneRunFailures = 3
)

// FreshClone runs `coach-eval fresh-clone --coach <binary>`: it measures the
// binary against Corpus in a temporary directory and prints the report.
func FreshClone(args []string, stdout, stderr io.Writer) int {
	return freshClone(args, stdout, stderr, measureWithBinary)
}

func measureWithBinary(ctx context.Context, coach, home, work string) Report {
	return Measure(ctx, GitCloner{}, ExecRunner{Coach: coach, Home: home}, work, Corpus)
}

type measurer func(ctx context.Context, coach, home, work string) Report

func freshClone(args []string, stdout, stderr io.Writer, measure measurer) int {
	flags := flag.NewFlagSet("fresh-clone", flag.ContinueOnError)
	flags.SetOutput(stderr)
	coach := flags.String("coach", "", "path to the coach binary to measure")
	if err := flags.Parse(args); err != nil || *coach == "" || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: coach-eval fresh-clone --coach <binary>")
		return FreshCloneInputBad
	}
	work, err := os.MkdirTemp("", "coach-fresh-clone-")
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval fresh-clone: %v\n", err)
		return FreshCloneInputBad
	}
	defer os.RemoveAll(work)
	home, err := os.MkdirTemp(work, "home-")
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval fresh-clone: %v\n", err)
		return FreshCloneInputBad
	}
	report := measure(context.Background(), *coach, home, work)
	report.Write(stdout)
	if ended, total := report.Ratio(); ended < total {
		return FreshCloneRunFailures
	}
	return FreshCloneComplete
}
