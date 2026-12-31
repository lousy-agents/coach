// Command noshowspike prints noshow's report for one directory as JSON.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"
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
	var repository fs.FS
	if os.Getenv("NOSHOW_DIRFS") == "1" {
		repository = dirFS{os.DirFS(os.Args[1]).(fs.ReadLinkFS)}
	} else {
		confined, err := osfs.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "open:", err)
			os.Exit(3)
		}
		defer confined.Close()
		repository = confined
	}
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

// dirFS is os.DirFS, which does not confine links, with link text in the form noshow reads.
type dirFS struct{ fs.ReadLinkFS }

func (d dirFS) ReadLink(name string) (string, error) {
	target, err := d.ReadLinkFS.ReadLink(name)
	if os.Getenv("NOSHOW_HOST_WINDOWS") == "1" {
		target = strings.ReplaceAll(target, `\`, "/")
		if len(target) > 1 && target[1] == ':' {
			target = "/"
		}
	}
	if strings.HasPrefix(target, "/") {
		target = "/"
	}
	return target, err
}
