// Command scan-limit-fixture writes a synthetic multi-module Go repository near the Go project scan limits, so that
// their values can be measured again (#1498).
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	s := shape{}
	flag.IntVar(&s.files, "files", 19900, "Go files to write")
	flag.IntVar(&s.bytes, "bytes", 99<<20, "bytes of Go source to aim for")
	flag.IntVar(&s.modules, "modules", 8, "modules to spread the files over")
	out := flag.String("out", "", "empty directory to write into")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "scan-limit-fixture: --out is required")
		os.Exit(2)
	}
	if err := generate(*out, s); err != nil {
		fmt.Fprintln(os.Stderr, "scan-limit-fixture:", err)
		os.Exit(1)
	}
}
