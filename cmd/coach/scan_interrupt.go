package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// interruptGrace is how long a cancelled scan has to tear down before the process ends by the signal anyway. It is more
// than the sidecar's own teardown takes.
const interruptGrace = 10 * time.Second

// scanInterrupt cancels a scan's context on SIGINT or SIGTERM. The sidecar runs in a process group of its own so that
// its descendants can be killed with it, which also takes it out of the terminal's foreground group: a Ctrl-C no longer
// reaches it, and only the context's cancellation stops it (#1109).
type scanInterrupt struct {
	ctx      context.Context
	cancel   context.CancelFunc
	signals  chan os.Signal
	received atomic.Value
	grace    time.Duration
	end      func(os.Signal)
	mu       sync.Mutex
	deadline *time.Timer
}

func newScanInterrupt() *scanInterrupt {
	ctx, cancel := context.WithCancel(context.Background())
	interrupt := &scanInterrupt{ctx: ctx, cancel: cancel, signals: make(chan os.Signal, 1), grace: interruptGrace, end: endBySignal}
	signal.Notify(interrupt.signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case received := <-interrupt.signals:
			interrupt.received.Store(received)
			interrupt.endAfterGrace(received)
			cancel()
		case <-ctx.Done():
		}
	}()
	return interrupt
}

// endAfterGrace ends the process by the signal when the scan has not returned by itself in time: a call that does not look
// at the context, such as a read that blocks, would otherwise leave the signal unanswered for as long as it lasts. It is
// armed before the context is cancelled, so a scan that returns at once finds the deadline there to stop.
func (interrupt *scanInterrupt) endAfterGrace(received os.Signal) {
	interrupt.mu.Lock()
	defer interrupt.mu.Unlock()
	end := interrupt.end
	interrupt.deadline = time.AfterFunc(interrupt.grace, func() { end(received) })
}

// setGrace replaces the grace and what ends the process, which a test needs to observe the end without suffering it.
func (interrupt *scanInterrupt) setGrace(grace time.Duration, end func(os.Signal)) {
	interrupt.mu.Lock()
	defer interrupt.mu.Unlock()
	interrupt.grace, interrupt.end = grace, end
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
		interrupt.mu.Lock()
		if interrupt.deadline != nil {
			interrupt.deadline.Stop()
		}
		end := interrupt.end
		interrupt.mu.Unlock()
		end(received)
	}
}
