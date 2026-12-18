package evalfreshclone

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

const defaultCloneTimeout = 5 * time.Minute

// GitCloner fetches exactly one pinned commit, shallow, into a new directory. Timeout bounds the whole clone and
// defaults to five minutes; credential prompts are disabled so a repository that wants a login fails instead of waiting.
type GitCloner struct{ Timeout time.Duration }

// Clone implements Cloner.
func (c GitCloner) Clone(ctx context.Context, repo Repo, dir string) error {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = defaultCloneTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"remote", "add", "origin", repo.URL},
		{"fetch", "--quiet", "--depth", "1", "origin", repo.SHA},
		{"checkout", "--quiet", "FETCH_HEAD"},
	} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		// git-remote-http can outlive a killed git and hold the output pipe open
		cmd.WaitDelay = time.Second
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w: %s", args[0], err, out)
		}
	}
	return nil
}
