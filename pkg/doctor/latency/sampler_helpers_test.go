package latency_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// sampler is this package's test binary, built against one commit's doctor, that times every budgeted call and writes
// the times to a file.
type sampler string

const latencyPackage = "pkg/doctor/latency"

// buildSampler builds the test binary of the commit whose files are in tree. It takes this commit's own copy of the
// package, so that both sides time the same calls in the same way, even when the other commit has no such package yet. If
// that copy does not build against the other commit's doctor, whose API may differ, it takes the package as it is there.
func buildSampler(tree, own, dir string) (built sampler, note string, err error) {
	binary := filepath.Join(dir, "sampler.test")
	overlay, err := overlayOfPackage(tree, own, dir)
	if err != nil {
		return "", "", err
	}
	withOwn := goTestBuild(tree, binary, "-overlay="+overlay)
	if withOwn == nil {
		return sampler(binary), "", nil
	}
	if withTheirs := goTestBuild(tree, binary); withTheirs != nil {
		return "", "", errors.Join(withOwn, withTheirs)
	}
	return sampler(binary), "this commit's checks do not build against the commit before, so that commit times its calls with its own: " + withOwn.Error(), nil
}

func goTestBuild(tree, binary string, flags ...string) error {
	build := exec.Command("go", append(append([]string{"test", "-c", "-o", binary}, flags...), "./"+latencyPackage)...)
	build.Dir = tree
	if output, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("go test -c in %s: %w\n%s", tree, err, output)
	}
	return nil
}

// overlayOfPackage writes the go command's file that puts own in the place of tree's package. No file in tree changes, so
// that a developer can name a checkout they work in.
func overlayOfPackage(tree, own, dir string) (string, error) {
	replaced := map[string]string{}
	there := filepath.Join(tree, filepath.FromSlash(latencyPackage))
	// The go command finds no package in a folder that only the overlay has.
	if err := os.MkdirAll(there, 0o755); err != nil {
		return "", err
	}
	theirs, err := filepath.Glob(filepath.Join(there, "*.go"))
	if err != nil {
		return "", err
	}
	for _, file := range theirs {
		replaced[file] = ""
	}
	ours, err := filepath.Glob(filepath.Join(own, "*.go"))
	if err != nil {
		return "", err
	}
	for _, file := range ours {
		replaced[filepath.Join(there, filepath.Base(file))] = file
	}
	path := filepath.Join(dir, "overlay.json")
	text, err := json.Marshal(map[string]any{"Replace": replaced})
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, text, 0o644)
}
