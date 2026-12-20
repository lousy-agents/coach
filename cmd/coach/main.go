// Command coach is the composition-root CLI for the coach project.
package main

import (
	"os"
)

// version is set by GoReleaser's default ldflags (-X main.version) for release binaries; any other build reports "dev".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
