//go:build unix

package tstoolchain

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func probeScript(t *testing.T, body string) string {
	t.Helper()
	script := filepath.Join(t.TempDir(), "node")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func TestANodeProbeRunsFromADirectoryOfItsOwnAndNotTheScansWorkingDirectory(t *testing.T) {
	scan := t.TempDir()
	t.Chdir(scan)

	data, exitErr, err := runNodeProbe(context.Background(), probeScript(t, `pwd -P`))

	if err != nil || exitErr != nil {
		t.Fatalf("runNodeProbe = (%q, %v, %v)", data, exitErr, err)
	}
	ranIn := strings.TrimSpace(string(data))
	resolvedScan, _ := filepath.EvalSymlinks(scan)
	if ranIn == resolvedScan || strings.HasPrefix(ranIn, resolvedScan+string(filepath.Separator)) {
		t.Fatalf("the probe ran in %q, inside the scan's working directory %q", ranIn, resolvedScan)
	}
	if _, statErr := os.Stat(ranIn); statErr == nil {
		t.Fatalf("the probe's directory %q is still there after the probe", ranIn)
	}
}

func TestANodeProbeIsGivenTheMiseProbeEnvironmentAndNothingElse(t *testing.T) {
	t.Setenv("COACH_PROBE_LEAK", "leaked")
	t.Setenv("MISE_DATA_DIR", "/data")

	data, _, err := runNodeProbe(context.Background(), probeScript(t, `env | sort`))

	if err != nil {
		t.Fatal(err)
	}
	environment := string(data)
	if strings.Contains(environment, "COACH_PROBE_LEAK") {
		t.Errorf("the probe's environment holds a variable the probe is not given:\n%s", environment)
	}
	if !strings.Contains(environment, "MISE_DATA_DIR=/data") {
		t.Errorf("the probe's environment lacks MISE_DATA_DIR, which a shim needs to find the user's tools:\n%s", environment)
	}
}

func TestANodeProbeThatCannotHaveADirectoryOfItsOwnDoesNotRunAtAll(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	marker := filepath.Join(t.TempDir(), "ran")

	_, _, err := runNodeProbe(context.Background(), probeScript(t, `echo ran > `+marker))

	if err == nil {
		t.Fatal("runNodeProbe = nil error, want a probe that has no directory of its own refused")
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("the probe ran without a directory of its own")
	}
}
