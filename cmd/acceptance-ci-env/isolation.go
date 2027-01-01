package main

import (
	"os"
	"path/filepath"
)

// isolatedGitAndHome makes the empty HOME, the empty user-level git config and
// the temporary directory the tests run with, all inside runDir.
// COACH_REQUIRE_NONROOT=1 tells a spec that cannot build its state when the
// process can read past permissions, as root can, to fail instead of skipping:
// these runs are the ones that must exercise it.
func isolatedGitAndHome(runDir string) (map[string]string, error) {
	dirs := map[string]string{"HOME": "home", "XDG_CONFIG_HOME": "xdg", "TMPDIR": "tmp"}
	env := map[string]string{}
	for name, dir := range dirs {
		path := filepath.Join(runDir, dir)
		if err := os.MkdirAll(path, 0o755); err != nil {
			return nil, err
		}
		env[name] = path
	}
	emptyConfig := filepath.Join(runDir, "gitconfig")
	if err := os.WriteFile(emptyConfig, nil, 0o644); err != nil {
		return nil, err
	}
	env["GIT_CONFIG_GLOBAL"] = emptyConfig
	env["COACH_REQUIRE_NONROOT"] = "1"
	return env, nil
}
