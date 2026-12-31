// Command noshowspike prints noshow's report for one directory as JSON.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	"github.com/lousy-agents/coach/pkg/noshow/osfs"
)

func timeout() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("SPIKE_TIMEOUT")); err == nil {
		return d
	}
	return 60 * time.Second
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: noshowspike <dir>")
		os.Exit(2)
	}
	repository, err := osfs.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		os.Exit(3)
	}
	defer repository.Close()
	ctx, cancel := context.WithTimeout(context.Background(), timeout())
	defer cancel()
	report, err := noshow.Run(ctx, noshow.Input{FS: repository, ParallelReads: true, ListFiles: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "run:", err)
		os.Exit(3)
	}
	if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
		os.Exit(3)
	}
}
