package reviewrun_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const token = "stand-in-token-0123456789"

var allArms = []string{"none", "blind", "coach_hook", "coach_hook_then_blind", "coach_tool", "coach_tool_then_blind"}

var testPrompts = reviewrun.Prompts{
	"author":        "AUTHOR {{request}} | {{visible_test}}",
	"blind-review":  "REVIEW {{request}} | {{visible_test}}\n{{findings_list}}",
	"act":           "ACT\n{{findings}}\n{{visible_test}}",
	"coach-tool":    "TOOL\n{{findings_list}}\n{{visible_test}}",
	"findings-list": "Write to {{findings_path}}.\n",
}

// block is one run of a block with stand-ins, and all it left behind.
type block struct {
	sandbox  *standInSandbox
	settings reviewrun.Settings
	records  map[string]reviewrecords.Record
	order    []string
	limits   []reviewrun.Limits
	err      error
}

func newBlock(work agent) *block {
	clock := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	hash := strings.Repeat("0", 64)
	return &block{
		sandbox: &standInSandbox{agent: work},
		records: map[string]reviewrecords.Record{},
		settings: reviewrun.Settings{
			RunID: "run", Phase: "pilot", Arms: allArms, Seed: "seed", Prompts: testPrompts,
			Protocol: reviewrecords.Protocol{ID: "protocol", SHA256: hash},
			Versions: reviewrecords.Versions{
				Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: strings.Repeat("1", 40), BinarySHA256: hash},
				HookScriptSHA256: hash, TypeScript: "7.0.2", Isolation: "stand-in", ImageSHA256: hash, GeneratorVersion: "none",
				Solver:  reviewrecords.Solver{Name: "claude-code", Version: "2.1.358", Model: model, Effort: "high"},
				Prompts: testPrompts.Hashes(),
			},
			Steps: map[string]int{"author": 25, "review": 20, "act": 12, "review_and_act": 32},
			Caps:  reviewrun.Caps{Tokens: 1_000_000, Turns: 80, Timeout: time.Minute},
			Token: reviewrun.NewSecret(token),
			Now:   func() time.Time { clock = clock.Add(time.Second); return clock },
		},
	}
}

func (b *block) run() *block {
	GinkgoHelper()
	return b.runTask(filepath.Join("..", "reviewtasks", "testdata", "go-sample"))
}

func (b *block) runTask(dir string) *block {
	GinkgoHelper()
	task, err := reviewtasks.Load(dir)
	Expect(err).NotTo(HaveOccurred())
	b.err = reviewrun.Run(context.Background(), b.settings, b.sandbox, reviewrun.Block{Task: task, Attempt: 1},
		func(limits reviewrun.Limits) { b.limits = append(b.limits, limits) },
		func(record reviewrecords.Record) error {
			b.records[record.Step] = record
			b.order = append(b.order, record.Step)
			_, err := reviewrecords.Encode(record)
			return err
		})
	return b
}

// broken is the block's error as a fault that starts it again.
func (b *block) broken() *reviewrun.Broken {
	GinkgoHelper()
	broken, is := reviewrun.IsBroken(b.err)
	Expect(is).To(BeTrue(), "the block ended with %v", b.err)
	return broken
}

func realPrompts() string {
	dir := filepath.Join("..", "..", "..", "..", "docs", "evaluation", "review-study", "prompts")
	_, err := os.Stat(dir)
	Expect(err).NotTo(HaveOccurred())
	return dir
}

func known(value reviewrecords.Measured[int64]) int64 {
	GinkgoHelper()
	number, is := value.Value()
	Expect(is).To(BeTrue(), "the measurement is unknown")
	return number
}
