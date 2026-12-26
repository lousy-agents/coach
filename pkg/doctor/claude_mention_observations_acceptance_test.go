package doctor_test

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// observedMentions is which files one version of Claude Code put before the model for the @ mentions in one of its own
// files, Reads, when that was used. It is recorded data: no test runs Claude Code.
type observedMentions struct {
	ClaudeCode string `json:"claude_code"`
	Rows       []struct {
		About  string            `json:"about"`
		Reads  string            `json:"reads"`
		Files  map[string]string `json:"files"`
		Loaded []string          `json:"loaded"`
	} `json:"rows"`
}

func readObservedMentions() observedMentions {
	body, err := os.ReadFile("testdata/claude-code/mentions-2.1.358.json")
	if err != nil {
		panic(err)
	}
	var observed observedMentions
	if err := json.Unmarshal(body, &observed); err != nil {
		panic(err)
	}
	return observed
}

var _ = Describe("which files Claude Code 2.1.358 loaded for the @ mentions in a command, a skill and other files (docs/doctor/claude-code-load-set.md)", func() {
	completeWithout := func(files map[string]string, left string) bool {
		tree := fstest.MapFS{}
		for name, content := range files {
			if name != left {
				tree[name] = file(content)
			}
		}
		return runOnce(doctor.Input{FS: tree}).Complete
	}
	// undecided are the rows with a mention that Claude Code found nothing for, or whose file doctor cannot look for.
	undecided := []string{"command missing: both places", "command: only beside it", "skill missing: both places", "skill: only beside it", "above the root"}

	for _, row := range readObservedMentions().Rows {
		It(row.About, func() {
			if slices.Contains(undecided, row.About) {
				Expect(completeWithout(row.Files, "")).To(BeFalse())
				return
			}
			Expect(completeWithout(row.Files, "")).To(BeTrue())
			for _, name := range slices.Sorted(maps.Keys(row.Files)) {
				isProse := name == "notes" || name == row.Reads
				Expect(completeWithout(row.Files, name)).To(Equal(isProse || !slices.Contains(row.Loaded, name)), "without "+name)
			}
		})
	}
})
