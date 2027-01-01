// Command tidebook answers questions about the tide from tide tables.
package main

import (
	"errors"
	"fmt"
	"os"

	"example.com/tidebook/internal/cli"
)

func main() {
	err := cli.Run(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "tidebook:", err)
	var wrongCall *cli.UsageError
	if errors.As(err, &wrongCall) {
		os.Exit(2)
	}
	os.Exit(1)
}
