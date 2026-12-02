//go:build unix

package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// A scan that is blocked in a call that does not look at its context cannot tear itself down, so a signal it was
// cancelled for must still end the process once the grace has passed (#1178).
func TestAScanThatNeverReturnsIsEndedBySignalAfterTheGrace(t *testing.T) {
	ended := make(chan os.Signal, 1)
	interrupt := newScanInterruptWith(50*time.Millisecond, func(received os.Signal) { ended <- received })
	t.Cleanup(interrupt.Release)

	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}

	select {
	case received := <-ended:
		if received != syscall.SIGTERM {
			t.Errorf("ended by %v, want SIGTERM", received)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a scan that never returned was still running 5 s after SIGTERM")
	}
}

func TestAScanThatReturnsInTimeIsNotEndedTwice(t *testing.T) {
	ended := make(chan os.Signal, 2)
	interrupt := newScanInterruptWith(300*time.Millisecond, func(received os.Signal) { ended <- received })
	t.Cleanup(interrupt.Release)

	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	<-interrupt.Context().Done()
	interrupt.EndIfSignalled()
	time.Sleep(600 * time.Millisecond)

	if len(ended) != 1 {
		t.Errorf("the process was ended %d times, want once", len(ended))
	}
}
