//go:build unix

package projectmodel_test

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

func processGone(pid int) bool { return syscall.Kill(pid, 0) == syscall.ESRCH }

func TestProcessGoneCountsATerminatedProcessNobodyHasWaitedFor(t *testing.T) {
	command := exec.Command("sleep", "60")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = command.Wait() }()
	if processGone(command.Process.Pid) {
		t.Fatal("a running process is reported gone")
	}
	if err := syscall.Kill(command.Process.Pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !processGone(command.Process.Pid) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if !processGone(command.Process.Pid) {
		t.Fatal("a killed process that has not been waited for (a zombie) is reported alive")
	}
}
