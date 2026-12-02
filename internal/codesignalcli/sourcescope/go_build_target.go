package sourcescope

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// runGoIn runs the go command in a directory of committed bytes. The directory is not trusted: a go.mod there
// can name a toolchain for go to fetch and run, and a .git directory there, if one were ever written, would be
// a repository whose config names programs git runs. So the toolchain is the one installed, whatever the
// caller set, and the callers pass -buildvcs=false, which go would otherwise answer by running git. The go that
// runs is one that PATH names outside the roots, the repository and the copy of it, and runs with the PATH that
// leaves out what is under them, so that nothing the repository holds is looked up as go or as a program of go's. It is started in
// a directory of its own, and moves into the copy itself, so that a version manager's go does not read the copy's configuration.
func runGoIn(dir string, roots []string, args ...string) ([]byte, error) {
	goCommand, path, err := goOutside(os.Getenv("PATH"), append([]string{dir}, roots...)...)
	if err != nil {
		return nil, err
	}
	home, err := os.MkdirTemp("", "coach-go-")
	if err != nil {
		return nil, fmt.Errorf("making a directory to start go in: %w", err)
	}
	defer func() { _ = os.RemoveAll(home) }()
	command := exec.Command(goCommand, inDirectory(dir, args)...)
	command.Dir = home
	command.Env = append(withoutPath(os.Environ()), "PATH="+path, "GOTOOLCHAIN=local", "MISE_CEILING_PATHS="+filepath.Dir(home))
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil && stderr.Len() > 0 {
		return nil, fmt.Errorf("%s: %s", err, strings.TrimSpace(stderr.String()))
	}
	return output, err
}

// inDirectory tells the go command, after its own subcommand, to work in dir: go is started in a directory of its own and moves
// there, so that what a version manager reads when it starts go is not the configuration of the directory it works in.
func inDirectory(dir string, args []string) []string {
	return append([]string{args[0], "-C", dir}, args[1:]...)
}

func withoutPath(environment []string) []string {
	kept := make([]string, 0, len(environment))
	for _, entry := range environment {
		if !strings.HasPrefix(entry, "PATH=") {
			kept = append(kept, entry)
		}
	}
	return kept
}

// snapshotBuildTarget preserves the meaning of relative package patterns
// supplied from a subdirectory while making them point at the HEAD snapshot.
func snapshotBuildTarget(target, repositoryRoot, invocationDir, snapshotDir string) (string, error) {
	resolvedInvocationDir, err := filepath.EvalSymlinks(invocationDir)
	if err != nil {
		return "", fmt.Errorf("resolving invocation directory: %w", err)
	}
	if filepath.IsAbs(target) {
		resolvedTarget, err := filepath.EvalSymlinks(target)
		if err != nil {
			return "", fmt.Errorf("resolving build target: %w", err)
		}
		rel, err := filepath.Rel(repositoryRoot, resolvedTarget)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("build target %q is outside the repository", target)
		}
		return filepath.Join(snapshotDir, rel), nil
	}
	if !strings.HasPrefix(target, ".") {
		return target, nil
	}
	relDir, err := filepath.Rel(repositoryRoot, resolvedInvocationDir)
	if err != nil {
		return "", fmt.Errorf("resolving build target: %w", err)
	}
	return filepath.Join(snapshotDir, relDir, target), nil
}
