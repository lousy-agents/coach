package tstoolchain

import (
	"context"
	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/subprocess"
)

const (
	miseProbeTimeout   = 10 * time.Second
	MaxMiseProbeOutput = 4 << 10
)

// runMiseProbe runs one read-only `mise` subcommand -- never `mise install`
// or any other mutating subcommand. ok is false unless the probe ran fully
// confined, so a probe that cannot be confined does not run at all. A
// non-zero exit is reported in exitErr rather than as a failed probe.
func runMiseProbe(ctx context.Context, args ...string) (out string, exitErr error, ok bool) {
	if _, lookErr := exec.LookPath("mise"); lookErr != nil {
		return "", nil, false
	}
	// The working directory is private per probe rather than a fixed shared
	// path: mise resolves configuration by walking up from it, so a
	// predictable path under TMPDIR would let another local user plant
	// configuration the probe then loads.
	probeDir, tempErr := os.MkdirTemp("", "coach-mise-probe-")
	if tempErr != nil {
		return "", nil, false
	}
	defer func() { _ = os.RemoveAll(probeDir) }()

	data, exitErr, probeErr := subprocess.ProbeAt(ctx, miseProbeTimeout, MaxMiseProbeOutput, probeDir, MiseProbeEnvIn(probeDir), "mise", args...)
	if probeErr != nil {
		return "", nil, false
	}
	return strings.TrimSpace(string(data)), exitErr, true
}

// MiseProbeEnvIn is MiseProbeEnv for a probe that runs in probeDir: mise looks for configuration in the directories above its
// working directory, and probeDir is made under the system's temporary directory, so the search is stopped at the directory it
// is made in.
func MiseProbeEnvIn(probeDir string) []string {
	return append(MiseProbeEnv(), "MISE_CEILING_PATHS="+filepath.Dir(probeDir))
}

func MiseProbeEnv() []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
	}
	for _, key := range []string{"MISE_DATA_DIR", "MISE_CONFIG_DIR", "XDG_DATA_HOME", "XDG_CONFIG_HOME"} {
		if value := os.Getenv(key); value != "" {
			env = append(env, key+"="+value)
		}
	}
	return env
}

// readMiseProjectConfigFile reads a project's mise.toml for hazard scanning.
// A missing or unreadable file is not itself a hazard signal here --
// evaluateMiseProjectOrigin already reports that distinctly (unconfigured or
// unreadable); this just has nothing to scan.
func readMiseProjectConfigFile(dir string) (string, bool) {
	data, err := boundedfs.ReadFile(dir, "mise.toml", boundedfs.MaxConfigBytes)
	if err != nil {
		return "", false
	}
	return string(data), true
}

func miseProjectConfigReadable(dir string) bool {
	_, ok := readMiseProjectConfigFile(dir)
	return ok
}

// miseProjectConfigExists distinguishes a scope that configures nothing from
// one Coach cannot verify: Lstat, not Stat, so a dangling symlink counts as
// present-but-unreadable rather than absent.
func miseProjectConfigExists(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, "mise.toml"))
	return err == nil
}
