//go:build windows

// Command consoleevent sends one event to every process of another process's console, as its keyboard or its close
// button would.
package main

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
	"time"
)

const windowClose = 0x10 // WM_CLOSE

var (
	kernel = syscall.NewLazyDLL("kernel32.dll")
	user   = syscall.NewLazyDLL("user32.dll")
)

func call(procedure *syscall.LazyProc, arguments ...uintptr) uintptr {
	result, _, err := procedure.Call(arguments...)
	if result == 0 {
		fmt.Fprintf(os.Stderr, "%s: %v\n", procedure.Name, err)
		os.Exit(1)
	}
	return result
}

func main() {
	pid, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	_, _, _ = kernel.NewProc("FreeConsole").Call()
	call(kernel.NewProc("AttachConsole"), uintptr(pid))
	// The event reaches this process too, because it has to join the console. Joining one drops the handler that Go
	// set at the start, so os/signal can't be used.
	received := make(chan struct{}, 1)
	handler := syscall.NewCallback(func(event uintptr) uintptr {
		received <- struct{}{}
		if event == syscall.CTRL_CLOSE_EVENT {
			// Windows ends the process as soon as this returns, which would hide the exit code of main.
			select {}
		}
		return 1
	})
	call(kernel.NewProc("SetConsoleCtrlHandler"), handler, 1)
	switch os.Args[1] {
	case "ctrl-c":
		call(kernel.NewProc("GenerateConsoleCtrlEvent"), syscall.CTRL_C_EVENT, 0)
	case "ctrl-break":
		call(kernel.NewProc("GenerateConsoleCtrlEvent"), syscall.CTRL_BREAK_EVENT, 0)
	case "close":
		window := call(kernel.NewProc("GetConsoleWindow"))
		call(user.NewProc("PostMessageW"), window, windowClose, 0, 0)
	default:
		panic("unknown event " + os.Args[1])
	}
	// Leaving the console earlier would drop the handler just as the event arrives.
	select {
	case <-received:
	case <-time.After(10 * time.Second):
		fmt.Fprintln(os.Stderr, "the event did not arrive")
		os.Exit(1)
	}
}
