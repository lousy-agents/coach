// Command choirlib keeps the music library of a choir.
package main

import (
	"os"
	"time"

	"example.com/choirlib/internal/command"
)

func main() {
	app := command.App{Out: os.Stdout, Err: os.Stderr, Now: time.Now}
	os.Exit(app.Run(os.Args[1:]))
}
