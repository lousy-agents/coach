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
	report := Measure(context.Background(), GitCloner{}, ExecRunner{Coach: *coach, Home: home}, work, Corpus)
	report.Write(stdout)
	if ended, total := report.Ratio(); ended < total {
		return FreshCloneRunFailures
	}
	return FreshCloneComplete
}
