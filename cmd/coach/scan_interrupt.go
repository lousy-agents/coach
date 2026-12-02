package main

import (
	"context"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
)

// scanInterrupt cancels a scan's context on SIGINT or SIGTERM. The sidecar runs in a process group of its own so that
// its descendants can be killed with it, which also takes it out of the terminal's foreground group: a Ctrl-C no longer
// reaches it, and only the context's cancellation stops it (#1109).
type scanInterrupt struct {
	ctx      context.Context
	cancel   context.CancelFunc
	signals  chan os.Signal
	received atomic.Value
}

func newScanInterrupt() *scanInterrupt {
	ctx, cancel := context.WithCancel(context.Background())
	interrupt := &scanInterrupt{ctx: ctx, cancel: cancel, signals: make(chan os.Signal, 1)}
	signal.Notify(interrupt.signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case received := <-interrupt.signals:
			interrupt.received.Store(received)
			cancel()
		case <-ctx.Done():
		}
	}()
	return interrupt
}

func (interrupt *scanInterrupt) Context() context.Context { return interrupt.ctx }

func (interrupt *scanInterrupt) Release() {
	signal.Stop(interrupt.signals)
	interrupt.cancel()
}

// EndIfSignalled ends the process by the signal the scan was cancelled for, after the scan has torn down what it
// started, so that the exit status is the one an unhandled signal gives.
func (interrupt *scanInterrupt) EndIfSignalled() {
	if received, signalled := interrupt.received.Load().(os.Signal); signalled {
		endBySignal(received)
	}
}
