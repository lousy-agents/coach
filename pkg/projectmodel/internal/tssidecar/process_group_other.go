//go:build !unix

package tssidecar

import (
	"os/exec"
	"syscall"
)

// ownProcessGroup is nil where process groups are not available; the sidecar is then killed alone, as before.
func ownProcessGroup() *syscall.SysProcAttr { return nil }

func cancelProcessTree(cmd *exec.Cmd) func() error {
	return func() error { return cmd.Process.Kill() }
}
