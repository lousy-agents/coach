// Command airlog plans the music of a small radio station.
package main

import (
	"os"

	"example.com/airlog/internal/console"
)

func main() {
	os.Exit(console.Main(os.Args[1:], os.Stdout, os.Stderr))
}
