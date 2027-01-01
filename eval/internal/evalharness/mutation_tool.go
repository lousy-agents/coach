package evalharness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// PinnedGremlinsVersion is the Gremlins the eval module's tool directive requires; ResolveGremlins fails if
// eval/go.mod moves without it, so every host judges mutants with the same tool.
const PinnedGremlinsVersion = "v0.6.0"

const gremlinsModule = "github.com/go-gremlins/gremlins"

// ErrGremlinsUnavailable marks a pinned Gremlins that cannot be built from the module cache.
var ErrGremlinsUnavailable = errors.New("evalharness: pinned gremlins unavailable offline")

// offlineGoEnv keeps `go tool` from downloading a module or a toolchain: it is applied after any caller
// environment, so a caller cannot reopen lookup.
var offlineGoEnv = []string{"GOPROXY=off", "GOTOOLCHAIN=local"}

// Gremlins runs a pinned Gremlins binary.
type Gremlins struct {
	Binary  string
	Version string
	// Limit is how long one run may take before it is killed; zero means DefaultGremlinsLimit.
	Limit time.Duration
}

// ResolveGremlins builds the eval module's pinned Gremlins from the module cache alone and checks its version.
// env adds to the inherited environment. Pinning the tool is a development-time download; running the gate
// never fetches.
func ResolveGremlins(evalModuleDir string, env []string) (Gremlins, error) {
	if err := checkGremlinsRequirement(evalModuleDir); err != nil {
		return Gremlins{}, err
	}
	var stdout, stderr bytes.Buffer
	command := exec.Command("go", "tool", "-n", "gremlins")
	command.Dir = evalModuleDir
	command.Env = append(append(os.Environ(), env...), offlineGoEnv...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return Gremlins{}, fmt.Errorf("%w: %v: %s; download it once with `go mod download` in the eval module",
			ErrGremlinsUnavailable, err, strings.TrimSpace(stderr.String()))
	}
	gremlins := Gremlins{Binary: strings.TrimSpace(stdout.String()), Version: PinnedGremlinsVersion}
	return gremlins, gremlins.CheckVersion()
}

// checkGremlinsRequirement refuses a go.mod that requires any Gremlins other than the pinned one. It reads the file
// alone, so a moved requirement is named as such even where the module it moved to was never downloaded.
func checkGremlinsRequirement(moduleDir string) error {
	goMod := filepath.Join(moduleDir, "go.mod")
	var stderr bytes.Buffer
	command := exec.Command("go", "mod", "edit", "-json", goMod)
	command.Env = append(os.Environ(), offlineGoEnv...)
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return fmt.Errorf("read %s: %w: %s", goMod, err, strings.TrimSpace(stderr.String()))
	}
	var module struct {
		Require []struct{ Path, Version string }
	}
	if err := json.Unmarshal(output, &module); err != nil {
		return fmt.Errorf("read %s: %w", goMod, err)
	}
	found := "no gremlins"
	for _, required := range module.Require {
		if required.Path != gremlinsModule {
			continue
		}
		if required.Version == PinnedGremlinsVersion {
			return nil
		}
		found = "gremlins " + required.Version
	}
	return fmt.Errorf("%s requires %s, but the pinned version is %s; restore it with `go get -tool %s/cmd/gremlins@%s && go mod edit -go=%s && go mod tidy` in that module",
		goMod, found, PinnedGremlinsVersion, gremlinsModule, PinnedGremlinsVersion, evalgen.GoDirective)
}

// CheckVersion refuses a binary built from any Gremlins module version other than the pinned one.
func (g Gremlins) CheckVersion() error {
	output, err := exec.Command("go", "version", "-m", g.Binary).Output()
	if err != nil {
		return fmt.Errorf("read gremlins build info: %w", err)
	}
	version, found := gremlinsModuleVersion(string(output))
	if !found {
		return fmt.Errorf("gremlins binary %s carries no %s module version; the pinned version is %s", g.Binary, gremlinsModule, g.Version)
	}
	if version != g.Version {
		return fmt.Errorf("gremlins is %s, but the pinned version is %s", version, g.Version)
	}
	return nil
}

// gremlinsModuleVersion reads the Gremlins module's version from `go version -m` output.
func gremlinsModuleVersion(buildInfo string) (string, bool) {
	for _, line := range strings.Split(buildInfo, "\n") {
		if fields := strings.Fields(line); len(fields) >= 3 && fields[0] == "mod" && fields[1] == gremlinsModule {
			return fields[2], true
		}
	}
	return "", false
}
