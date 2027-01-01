package reviewhost

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// These are fixed in the program, so that nothing it reads can send it to another repository or branch.
const (
	repositoryName = "lousy-agents/coach"
	repositoryURL  = "https://github.com/" + repositoryName + ".git"
	studyBranch    = "claude/project-thread-06apl8"
	resultsBranch  = "review-study-results"
	recordsPath    = "eval/review-study/records"
)

// gitOutput runs git without ever waiting for a person: a login that needs one fails instead.
func gitOutput(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	// A connection that went silent ends after a minute, and every process that Git started ends with it.
	command := exec.CommandContext(ctx, "git", append([]string{"-c", "http.lowSpeedLimit=1", "-c", "http.lowSpeedTime=60"}, args...)...)
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = 5 * time.Second
	command.Dir = dir
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never")
	if os.Getenv("GIT_SSH_COMMAND") == "" {
		command.Env = append(command.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	var problems bytes.Buffer
	command.Stderr = &problems
	output, err := command.Output()
	if err != nil {
		if ctx.Err() != nil {
			err = errors.New("it took too long, or waited for a login")
		}
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, lastLine(problems.String()))
	}
	return string(output), nil
}

// dropStaleLocks removes what a killed Git leaves behind, which would stop every later call. Git calls here end within
// three minutes, and a second runner is kept out, so an older lock has no owner.
func dropStaleLocks(clone string) {
	_ = filepath.WalkDir(clone, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".lock") {
			return nil
		}
		if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > 5*time.Minute {
			_ = os.Remove(path)
		}
		return nil
	})
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[len(lines)-1]
}

// Remotes are where the runner reads and pushes. Only tests set them to anything but GitHub.
type Remotes struct {
	Study   string
	Results string
	API     string
}

// GitHubRemotes reads the study branch without a login, and pushes with the login that the checkout's origin uses.
func GitHubRemotes(ctx context.Context, checkout string) (Remotes, error) {
	origin, err := gitOutput(ctx, checkout, "remote", "get-url", "--push", "origin")
	if err != nil {
		return Remotes{}, err
	}
	origin = strings.TrimSpace(origin)
	name := strings.TrimSuffix(origin, ".git")
	if !strings.HasSuffix(name, "github.com/"+repositoryName) && !strings.HasSuffix(name, "github.com:"+repositoryName) {
		return Remotes{}, fmt.Errorf("this checkout's origin is not %s on GitHub", repositoryName)
	}
	return Remotes{Study: repositoryURL, Results: origin, API: "https://api.github.com"}, nil
}

// FetchStudy brings the study branch into the runner's own bare repository, never into the owner's checkout.
func FetchStudy(ctx context.Context, home Home, remotes Remotes) error {
	clone := home.studyClone()
	dropStaleLocks(clone)
	if err := os.MkdirAll(clone, 0o700); err != nil {
		return err
	}
	if _, err := gitOutput(ctx, clone, "init", "--quiet", "--bare"); err != nil {
		return err
	}
	_, err := gitOutput(ctx, clone, "fetch", "--quiet", "--no-tags", remotes.Study, "+refs/heads/"+studyBranch+":"+studyRef)
	return err
}
