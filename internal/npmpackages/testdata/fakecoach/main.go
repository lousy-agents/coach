// Command fakecoach stands in for the coach binary, and reports how it was started.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// These are set at link time. Go records a version set this way in the binary, as it does in a coach release.
var (
	version  = "unset"
	platform = "unset"

	// buildSettings holds the lines that Go would have written in a binary built for platform.
	buildSettings = "unset"
)

// patience ends a run whose signal never arrives, so that the spec fails instead of hanging.
func patience() time.Duration {
	if limit, err := time.ParseDuration(os.Getenv("FAKECOACH_PATIENCE")); err == nil {
		return limit
	}
	return 10 * time.Second
}

// cleanUp takes a moment when it is asked to, so that a launcher which ends coach early cuts its output short.
func cleanUp() {
	if moment, err := time.ParseDuration(os.Getenv("FAKECOACH_CLEANUP")); err == nil {
		time.Sleep(moment)
		fmt.Println("cleaned up")
	}
}

func main() {
	switch os.Getenv("FAKECOACH_MODE") {
	case "exit":
		code, err := strconv.Atoi(os.Getenv("FAKECOACH_EXIT"))
		if err != nil {
			panic(err)
		}
		os.Exit(code)
	case "handle-signal":
		received := make(chan os.Signal, 1)
		signal.Notify(received, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
		fmt.Println("ready")
		select {
		case name := <-received:
			fmt.Println(name)
			cleanUp()
			os.Exit(7)
		case <-time.After(patience()):
			fmt.Println("no signal arrived")
		}
	case "wait":
		fmt.Println("ready")
		time.Sleep(patience())
	default:
		report()
	}
}

func report() {
	stdin, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	directory, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	fmt.Fprint(os.Stderr, "written to standard error")
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"version":   version,
		"platform":  platform,
		"settings":  buildSettings,
		"args":      os.Args[1:],
		"directory": directory,
		"marker":    os.Getenv("FAKECOACH_MARKER"),
		"stdin":     string(stdin),
		"pid":       os.Getpid(),
	}); err != nil {
		panic(err)
	}
}
