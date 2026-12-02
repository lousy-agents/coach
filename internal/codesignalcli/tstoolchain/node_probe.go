package tstoolchain

import (
	"context"
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/subprocess"
)

// runNodeProbe runs node, or whatever stands in for it on PATH, from a working directory of its own with the environment the mise
// probes get. node may be a version manager's shim, and a shim reads the configuration of the directory it runs in and may run
// what that configuration names; the scan's own working directory is the repository's, so a probe run there would let the
// repository choose what runs. From a directory with no configuration the shim resolves node as it does anywhere else, from the
// user's own configuration.
func runNodeProbe(ctx context.Context, name string, args ...string) (data []byte, exitErr, err error) {
	probeDir, tempErr := os.MkdirTemp("", "coach-node-probe-")
	if tempErr != nil {
		return nil, nil, fmt.Errorf("starting %s: %w", name, tempErr)
	}
	defer func() { _ = os.RemoveAll(probeDir) }()
	return subprocess.ProbeAt(ctx, hostNodeVersionProbeTimeout, maxHostNodeVersionProbeOutput, probeDir, MiseProbeEnv(), name, args...)
}
