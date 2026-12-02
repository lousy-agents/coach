package tstoolchain

import (
	"context"
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/subprocess"
)

// runNodeProbe runs node from a working directory of its own, with the environment the mise probes get, as the mise and
// package-manager probes run.
func runNodeProbe(ctx context.Context, name string, args ...string) (data []byte, exitErr, err error) {
	probeDir, tempErr := os.MkdirTemp("", "coach-node-probe-")
	if tempErr != nil {
		return nil, nil, fmt.Errorf("starting %s: %w", name, tempErr)
	}
	defer func() { _ = os.RemoveAll(probeDir) }()
	return subprocess.ProbeAt(ctx, hostNodeVersionProbeTimeout, maxHostNodeVersionProbeOutput, probeDir, MiseProbeEnvIn(probeDir), name, args...)
}
