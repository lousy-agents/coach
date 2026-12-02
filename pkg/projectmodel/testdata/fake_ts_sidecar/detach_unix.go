//go:build unix

package main

import "syscall"

// detachedProcessAttributes put a command in a session of its own, outside the process group the sidecar client kills.
func detachedProcessAttributes() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }
