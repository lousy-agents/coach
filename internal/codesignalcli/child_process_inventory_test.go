package codesignalcli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// childProcessStarters is every production file that starts a program, and why its working directory is acceptable. A program
// that is started from the repository can be one the repository's own configuration redirects (a version manager's shim reads
// the configuration of the directory it runs in), so a probe of the host runs from a directory of its own, and only a program
// that operates on the tree itself, or on a copy of committed bytes, or that a person has just approved, runs inside one.
var childProcessStarters = map[string]string{
	"internal/codesignalcli/gitrepo/git_command.go":         "git operates on the repository itself",
	"internal/codesignalcli/sourcescope/go_build_target.go": "go list reads a copy of committed bytes extracted to a directory of its own",
	"internal/codesignalcli/subprocess/probe.go":            "the shared probe; its callers choose the directory, and none may leave it empty",
	"internal/codesignalcli/tssetup/execute.go":             "the setup command a person has just approved, in the directory shown to them",
	"internal/codesignalcli/tssetup/mise_install.go":        "the mise install a person has just approved",
	"pkg/projectmodel/internal/tssidecar/process.go":        "the analyzer, started from its private directory with the real node binary",
	"internal/codesignalcli/tstoolchain/mise_probe.go":      "a private directory per probe",
	"internal/codesignalcli/tstoolchain/node_probe.go":      "a private directory per probe",
	"internal/codesignalcli/pkgmanager/version_probe.go":    "a private directory per probe",
}

var (
	processStart          = regexp.MustCompile(`exec\.Command(Context)?\(|subprocess\.Probe(At)?\(`)
	probeWithoutDirectory = regexp.MustCompile(`subprocess\.Probe\(|subprocess\.ProbeAt\([^,]+,[^,]+,[^,]+,\s*""`)
)

func productionSourceFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	for _, top := range []string{"cmd", "internal", "pkg"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name := entry.Name()
			if entry.IsDir() && (name == "testdata" || name == "node_modules") {
				return fs.SkipDir
			}
			if !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
				relative, relErr := filepath.Rel(root, path)
				if relErr != nil {
					return relErr
				}
				files = append(files, filepath.ToSlash(relative))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func TestNoProductionFileStartsAProgramWithoutAReasonForItsWorkingDirectory(t *testing.T) {
	root := moduleRoot(t)
	tooling := []string{"cmd/acceptance-ci-env/", "cmd/thinproof-preflight/", "internal/tstestutil/", "internal/codesignalcli/internal/gitfixture/", "pkg/projectmodel/testdata/"}
	for _, file := range productionSourceFiles(t, root) {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		if !processStart.Match(data) || slices.ContainsFunc(tooling, func(prefix string) bool { return strings.HasPrefix(file, prefix) }) {
			continue
		}
		if _, listed := childProcessStarters[file]; !listed {
			t.Errorf("%s starts a program: say in childProcessStarters why its working directory is acceptable, or run it from a directory of its own", file)
		}
	}
}

func TestEveryListedStarterStillStartsAProgram(t *testing.T) {
	root := moduleRoot(t)
	for file := range childProcessStarters {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Errorf("%s is listed but cannot be read: %v", file, err)
			continue
		}
		if !processStart.Match(data) {
			t.Errorf("%s is listed in childProcessStarters but starts no program", file)
		}
	}
}

func TestNoProbeOfTheHostRunsFromTheScansWorkingDirectory(t *testing.T) {
	root := moduleRoot(t)
	for _, file := range productionSourceFiles(t, root) {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(file, "internal/codesignalcli/subprocess/") {
			continue
		}
		if probeWithoutDirectory.Match(data) {
			t.Errorf("%s runs a probe with no working directory of its own, so it runs in the scan's", file)
		}
	}
}
