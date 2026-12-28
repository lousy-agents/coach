package latency_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	// sampling is on the spec that a sampler runs.
	sampling = "sampling"
	// runsInARow is how many runs of each call a sampler makes before another one has its turn.
	runsInARow = 5
)

// samples holds the times of each call by its name, and why a call has none.
type samples struct {
	Taken  map[string]sample `json:"taken"`
	Failed map[string]string `json:"failed"`
}

func newSamples() samples { return samples{map[string]sample{}, map[string]string{}} }

// add makes each call runsInARow times in a new process and adds the times.
func (s samples) add(from sampler, all repositories, dir string, flags ...string) error {
	path := filepath.Join(dir, "samples.json")
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	arguments := []string{"-test.v", "-ginkgo.no-color", "-ginkgo.label-filter=" + sampling, "-ginkgo.fail-on-empty", "-repositories=" + string(all), "-samples-to=" + path}
	run := exec.Command(string(from), append(arguments, flags...)...)
	run.Dir = dir
	if output, err := run.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", from, err, output)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	latest := newSamples()
	if err := json.Unmarshal(text, &latest); err != nil {
		return err
	}
	for name, times := range latest.Taken {
		s.Taken[name] = append(s.Taken[name], times...)
	}
	for name, reason := range latest.Failed {
		s.Failed[name] = reason
	}
	return nil
}
