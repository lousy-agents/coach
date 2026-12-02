//go:build unix

package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// interruptEndingInto is a scanInterrupt that reports the signal it ends the process by to the returned channel, instead
// of ending the test binary, and that has the given grace.
func interruptEndingInto(t *testing.T, grace time.Duration) (*scanInterrupt, chan os.Signal) {
	t.Helper()
	ended := make(chan os.Signal, 2)
	interrupt := newScanInterrupt()
	interrupt.setGrace(grace, func(received os.Signal) { ended <- received })
	t.Cleanup(interrupt.Release)
	return interrupt, ended
}

func sendSelfSIGTERM(t *testing.T) {
	t.Helper()
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
}

// A scan that is blocked in a call that does not look at its context cannot tear itself down, so a signal it was
// cancelled for must still end the process once the grace has passed (#1178).
func TestAScanThatNeverReturnsIsEndedBySignalAfterTheGrace(t *testing.T) {
	_, ended := interruptEndingInto(t, 50*time.Millisecond)

	sendSelfSIGTERM(t)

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
	interrupt, ended := interruptEndingInto(t, 300*time.Millisecond)

	sendSelfSIGTERM(t)
	<-interrupt.Context().Done()
	interrupt.EndIfSignalled()
	time.Sleep(600 * time.Millisecond)

	if len(ended) != 1 {
		t.Errorf("the process was ended %d times, want once", len(ended))
	}
}
