//go:build unix

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// runAtOnce starts every scan, waits for all of them, and returns their results in the order of the scans.
func runAtOnce(scans []pipeScan, limit time.Duration) []pipeScanResult {
	results := make([]pipeScanResult, len(scans))
	var running sync.WaitGroup
	for i, scan := range scans {
		running.Add(1)
		go func() {
			defer running.Done()
			stderr, exitCode, elapsed := runCoachWithin(scan.repo, scan.env, limit, scan.terminal, scan.args...)
			results[i] = pipeScanResult{stderr: stderr, exitCode: exitCode, elapsed: elapsed}
		}()
	}
	running.Wait()
	return results
}

// runCoachWithin runs coach in repo and gives up on it after limit. An exit code of -1 means it was still
// running then; the stderr and the wall time are returned either way.
//
// coach runs in a process group of its own, and the whole group is killed when coach is given up on: a git child
// blocked on the pipe outlives a coach killed at the limit, and would otherwise keep running, and holding the
// repository open, long after the spec (#737).
func runCoachWithin(repo string, env []string, limit time.Duration, terminal *os.File, args ...string) (stderr []byte, exitCode int, elapsed time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	command := exec.CommandContext(ctx, commandPath, args...)
	command.Dir, command.Env = repo, env
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if terminal != nil {
		// A session leader leads its own process group too, so the group kill below still reaches git.
		command.Stdin = terminal
		command.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = 5 * time.Second
	var errBuf bytes.Buffer
	command.Stderr = &errBuf
	begin := time.Now()
	err := command.Run()
	elapsed = time.Since(begin)
	var exitErr *exec.ExitError
	if err != nil && ctx.Err() == nil && errors.As(err, &exitErr) {
		return errBuf.Bytes(), exitErr.ExitCode(), elapsed
	}
	if ctx.Err() != nil {
		return errBuf.Bytes(), -1, elapsed
	}
	return errBuf.Bytes(), 0, elapsed
}
