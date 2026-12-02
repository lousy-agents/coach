//go:build unix

package tssidecar

import (
	"os/exec"
	"syscall"
)

// ownProcessGroup starts the sidecar in a process group of its own, so that cancelling the call can end the compiler
// processes the sidecar starts as well as the sidecar.
func ownProcessGroup() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}

// cancelProcessTree kills the sidecar's whole process group: a descendant that outlives the sidecar keeps its stdout
// open, and the call, which reads to the end of that pipe, would otherwise wait for it.
func cancelProcessTree(cmd *exec.Cmd) func() error {
	return func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
