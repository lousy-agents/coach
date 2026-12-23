package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// dryRunSpec names one spec as ginkgo reports it: where its leaf node is and its full text. Specs a loop generates can
// share both, so selections are compared as counts rather than sets.
type dryRunSpec struct {
	File string
	Line int
	Text string
}

// dryRunSelection runs the cmd/coach test binary under ginkgo's dry run with filters and returns how often each spec
// would run. A dry run walks the spec tree with the same filters a real run applies, and runs no spec and no setup node.
func dryRunSelection(binary string, filters []string) map[dryRunSpec]int {
	report := filepath.Join(GinkgoT().TempDir(), "dry-run.json")
	arguments := append([]string{"-ginkgo.dry-run", "-ginkgo.json-report=" + report}, filters...)
	command := exec.Command(binary, arguments...)
	command.Dir = filepath.Join("..", "..", "cmd", "coach")
	output, err := command.CombinedOutput()
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "dry run %v: %s", filters, output)

	raw, err := os.ReadFile(report)
	ExpectWithOffset(1, err).NotTo(HaveOccurred())
	var suites []struct {
		SpecReports []struct {
			State                   string
			LeafNodeType            string
			LeafNodeText            string
			ContainerHierarchyTexts []string
			LeafNodeLocation        struct {
				FileName   string
				LineNumber int
			}
		}
	}
	ExpectWithOffset(1, json.Unmarshal(raw, &suites)).To(Succeed())
	selected := map[dryRunSpec]int{}
	for _, suite := range suites {
		for _, spec := range suite.SpecReports {
			if spec.LeafNodeType != "It" || spec.State != "passed" {
				continue
			}
			text := strings.Join(append(append([]string{}, spec.ContainerHierarchyTexts...), spec.LeafNodeText), " ")
			selected[dryRunSpec{filepath.Base(spec.LeafNodeLocation.FileName), spec.LeafNodeLocation.LineNumber, text}]++
		}
	}
	return selected
}

// shardDryRunFilters turns a shard's selection into the test binary's own flags. The allowlist spec in
// ts_project_backend_shards_acceptance_test.go admits no other selecting CLI flag, and the passthrough is the shard's -run.
func shardDryRunFilters(command string) []string {
	var filters []string
	for _, name := range []string{"label-filter", "focus-file", "skip-file"} {
		for _, value := range ginkgoFlagValues(command, name) {
			filters = append(filters, "-ginkgo."+name+"="+value)
		}
	}
	_, passthrough, _ := ginkgoCommand(command)
	return append(filters, passthrough...)
}

var _ = Describe("each labelled cmd/coach spec runs in exactly one ts-project-backend shard, as ginkgo itself selects specs", Ordered, ContinueOnFailure, func() {
	var binary string
	var toml string
	var labelled map[dryRunSpec]int
	shardSelections := map[string]map[dryRunSpec]int{}

	BeforeAll(func() {
		toml = readRepoText("mise.toml")
		binary = filepath.Join(GinkgoT().TempDir(), "coach.test")
		if runtime.GOOS == "windows" {
			binary += ".exe"
		}
		build := exec.Command("go", "test", "-race", "-c", "-o", binary, "./cmd/coach")
		build.Dir = filepath.Join("..", "..")
		output, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "building cmd/coach's test binary: %s", output)

		labelled = dryRunSelection(binary, []string{"-ginkgo.label-filter=ts-project-backend", "-test.run=Acceptance"})
		Expect(labelled).NotTo(BeEmpty())
		for _, shard := range tsProjectBackendShards {
			shardSelections[shard] = dryRunSelection(binary, shardDryRunFilters(shardCommand(toml, shard)))
		}
	})

	It("selects every labelled spec in some shard, and none in two, because a spec in two shards runs twice and one in none never runs", func() {
		times := map[dryRunSpec]int{}
		for _, selected := range shardSelections {
			for spec, count := range selected {
				times[spec] += count
			}
		}
		var missing, twice []string
		for spec, count := range labelled {
			if times[spec] < count {
				missing = append(missing, fmt.Sprintf("%s:%d %s", spec.File, spec.Line, spec.Text))
			}
		}
		for spec, count := range times {
			if count > labelled[spec] {
				twice = append(twice, fmt.Sprintf("%s:%d %s", spec.File, spec.Line, spec.Text))
			}
		}
		Expect(missing).To(BeEmpty(), "labelled specs no shard selects")
		Expect(twice).To(BeEmpty(), "specs more than one shard selects, or that a shard selects without the label")
	})

	It("splits the ts_layer_bypass_ specs, the costliest family, so that no shard runs more than 60% of them on one runner", func() {
		family := 0
		for spec, count := range labelled {
			if strings.HasPrefix(spec.File, "ts_layer_bypass_") {
				family += count
			}
		}
		Expect(family).To(BeNumerically(">", 0))
		for shard, selected := range shardSelections {
			held := 0
			for spec, count := range selected {
				if strings.HasPrefix(spec.File, "ts_layer_bypass_") {
					held += count
				}
			}
			Expect(float64(held)).To(BeNumerically("<=", 0.6*float64(family)), "%s selects %d of the %d ts_layer_bypass_ specs", shard, held, family)
		}
	})
})
