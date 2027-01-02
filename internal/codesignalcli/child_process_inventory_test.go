package codesignalcli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// childProcessStarters is every production file that starts a program, and why its working directory is acceptable. A probe of the
// host runs from a directory of its own; only a program that operates on the tree itself, or on a copy of committed bytes, or that
// a person has just approved, runs inside one.
var childProcessStarters = map[string]string{
	"internal/codesignalcli/gitrepo/git_command.go":                            "git operates on the repository itself",
	"internal/codesignalcli/sourcescope/go_build_target.go":                    "go list reads a copy of committed bytes extracted to a directory of its own",
	"internal/codesignalcli/subprocess/probe.go":                               "the shared probe; its callers choose the directory, and none may leave it empty",
	"internal/codesignalcli/tssetup/execute.go":                                "the setup command a person has just approved, in the directory shown to them",
	"internal/codesignalcli/tssetup/mise_install.go":                           "the mise install a person has just approved",
	"pkg/projectmodel/internal/tssidecar/process.go":                           "the analyzer, started from its private directory with the real node binary",
	"internal/codesignalcli/tstoolchain/mise_probe.go":                         "a private directory per probe",
	"internal/codesignalcli/tstoolchain/node_probe.go":                         "a private directory per probe",
	"internal/codesignalcli/pkgmanager/version_probe.go":                       "a private directory per probe",
	"internal/codesignalcli/tstoolchain/verifiedcompiler/host_npm.go":          "npm's version probe, in coach's own staging directory",
	"internal/codesignalcli/tstoolchain/verifiedcompiler/verified_compiler.go": "npm ci from coach's own staging directory, so no repository configuration applies",
}

var (
	processStart          = regexp.MustCompile(`exec\.Command(Context)?\(|subprocess\.Probe(At)?\(`)
	probeWithoutDirectory = regexp.MustCompile(`subprocess\.Probe\(|subprocess\.ProbeAt\([^,]+,[^,]+,[^,]+,\s*""`)
)

func TestNoProductionFileStartsAProgramWithoutAReasonForItsWorkingDirectory(t *testing.T) {
	for _, file := range productionFilesMatching(t, processStart) {
		if _, listed := childProcessStarters[file]; !listed && !isToolingFile(file) {
			t.Errorf("%s starts a program: say in childProcessStarters why its working directory is acceptable, or run it from a directory of its own", file)
		}
	}
}

func TestEveryListedStarterStillStartsAProgram(t *testing.T) {
	root := moduleRoot(t)
	for file := range childProcessStarters {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil || !processStart.Match(data) {
			t.Errorf("%s is listed in childProcessStarters but is unreadable or starts no program (%v)", file, err)
		}
	}
}

func TestNoProbeOfTheHostRunsFromTheScansWorkingDirectory(t *testing.T) {
	for _, file := range productionFilesMatching(t, probeWithoutDirectory) {
		if !strings.HasPrefix(file, "internal/codesignalcli/subprocess/") {
			t.Errorf("%s runs a probe with no working directory of its own, so it runs in the scan's", file)
		}
	}
}
