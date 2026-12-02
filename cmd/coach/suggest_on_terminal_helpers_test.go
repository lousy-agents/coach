package main

import (
	"bytes"
	"errors"
	"os/exec"
	"syscall"

	. "github.com/onsi/gomega"
)

// runCoachOnTerminal runs one coach invocation with a controlling terminal on stdin, as a person's terminal gives it, and
// stdout and stderr captured apart. Go --suggest-project-config refuses without one (#1171), so a spec that means a
// person running it uses this.
func runCoachOnTerminal(dir string, env []string, args ...string) (stdout, stderr []byte, exitCode int) {
	stdout, stderr, _, exitCode = startCoachBinaryWithControllingTerminal(commandPath, dir, env, args...).wait()
	return stdout, stderr, exitCode
}

// runInShellOnTerminal is runInShell with a controlling terminal on the shell's stdin: a person pasting a printed command
// into their terminal.
func runInShellOnTerminal(dir, command string) (output string, exitCode int) {
	master, slave := openPTYPair()
	defer master.Close()
	shell := exec.Command("sh", "-c", command)
	shell.Dir = dir
	shell.Stdin = slave
	shell.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	var combined bytes.Buffer
	shell.Stdout = &combined
	shell.Stderr = &combined
	err := shell.Run()
	ExpectWithOffset(1, slave.Close()).To(Succeed())
	if err == nil {
		return combined.String(), 0
	}
	var exitErr *exec.ExitError
	ExpectWithOffset(1, errors.As(err, &exitErr)).To(BeTrue(), "running %q: %v", command, err)
	return combined.String(), exitErr.ExitCode()
}
