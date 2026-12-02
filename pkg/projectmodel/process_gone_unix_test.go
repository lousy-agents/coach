//go:build unix

package projectmodel_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// processGone reports whether the process has terminated. A terminated process whose parent never waits for it, which
// is every orphan in a container whose PID 1 does not reap, stays a zombie that kill(pid, 0) still finds, so the
// zombie state in /proc counts as gone where /proc exists.
func processGone(pid int) bool {
	if syscall.Kill(pid, 0) == syscall.ESRCH {
		return true
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	afterCommand := string(stat)[strings.LastIndexByte(string(stat), ')')+1:]
	fields := strings.Fields(afterCommand)
	return len(fields) > 0 && fields[0] == "Z"
}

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
