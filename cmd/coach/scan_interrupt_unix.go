//go:build unix

package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

func endBySignal(received os.Signal) {
	number, ok := received.(syscall.Signal)
	if !ok {
		os.Exit(1)
	}
	signal.Reset(received)
	_ = syscall.Kill(os.Getpid(), number)
	time.Sleep(time.Second)
	os.Exit(128 + int(number))
}
