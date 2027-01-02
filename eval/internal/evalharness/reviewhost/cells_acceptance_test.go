package reviewhost_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// twoModels is a permission for the second study: it names each model with its effort, and no blind reviewer.
func twoModels(record map[string]any) {
	delete(record, "model")
	delete(record, "effort")
	record["covers"] = []any{"author"}
	record["models"] = []any{
		map[string]any{"model": "claude-opus-5-6", "effort": "high"}, map[string]any{"model": "claude-sonnet-5-6", "effort": "medium"},
	}
}

// useCells turns the study into one with cells: a model and effort, with or without the project's rules.
func (s *study) useCells(change func(draft map[string]any)) {
	GinkgoHelper()
	cells := []any{}
	for _, model := range [][2]string{{"sonnet", "medium"}, {"opus", "high"}} {
		for _, rules := range []bool{true, false} {
			cells = append(cells, map[string]any{
				"id": model[0] + map[bool]string{true: "_rules", false: "_no-rules"}[rules], "model": "claude-" + model[0] + "-5-6", "effort": model[1], "rules": rules,
			})
		}
	}
	s.draft["arms"] = []any{"coach_hook"}
	s.draft["cells"] = cells
	s.draft["trial"] = map[string]any{"tasks": []any{"go-01", "ts-02"}, "cells": []any{"sonnet_rules", "sonnet_no-rules", "opus_no-rules"}}
	s.draft["judging"] = map[string]any{"cheaper": "claude-sonnet-5-6", "stronger": "claude-opus-5-6"}
	s.draft["main"] = map[string]any{"cells": []any{"undecided", "undecided"}, "tasks": 4, "repeats": 2, "questions": map[string]any{"problems_left": "undecided", "complexity": "undecided"}}
	if change != nil {
		change(s.draft)
	}
	s.runner.Draft = s.parse()
	Expect(json.Unmarshal([]byte(permissionRecord(twoModels)), &s.runner.Permission)).To(Succeed())
	s.runner.Permission.Model, s.runner.Permission.Effort = "", ""
	s.runner.Permission.Caps.TokensPerRun, s.runner.Permission.Caps.TimeoutSeconds = 5_000_000, 1200
	s.runner.RunBlock = s.cellBlock
	s.showWhy()
}

// cellBlock notes what the agent of a block would have run as.
func (s *study) cellBlock(ctx context.Context, settings reviewrun.Settings, block reviewrun.Block, limits func(reviewrun.Limits), keep func(reviewhost.Record) error) error {
	s.mu.Lock()
	s.cells = append(s.cells, fmt.Sprintf("%s %s %s %s rules=%t repeat=%d", settings.Phase, block.Task.ID, settings.Versions.Solver.Model, settings.Versions.Solver.Effort, !block.Task.NoRules, block.Repeat))
	s.mu.Unlock()
	record := authorRecord(settings, block, s.now())
	record.BlockID, record.Repeat = block.ID(), block.Repeat
	return keep(record)
}

// showWhy prints the published status when a spec fails, because a waiting runner says there what it waits for.
func (s *study) showWhy() {
	DeferCleanup(func() {
		if CurrentSpecReport().Failed() {
			GinkgoWriter.Println(string(s.said.Contents()))
		}
	})
}

func decide(cells ...any) func(map[string]any) {
	return func(protocol map[string]any) {
		main := protocol["main"].(map[string]any)
		main["cells"], main["questions"] = cells, map[string]any{"problems_left": "dropped", "complexity": "asked"}
	}
}

var _ = Describe("A study of cells, each a model and effort with or without the project's rules", func() {
	var s *study

	BeforeEach(func() { s = newStudy() })

	It("runs each cell of the trial once on each of its tasks, as the model and effort that the cell names (R64)", func() {
		s.useCells(nil)
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(s.cells).To(ConsistOf(
			"pilot go-01 claude-sonnet-5-6 medium rules=true repeat=1", "pilot ts-02 claude-sonnet-5-6 medium rules=true repeat=1",
			"pilot go-01 claude-sonnet-5-6 medium rules=false repeat=1", "pilot ts-02 claude-sonnet-5-6 medium rules=false repeat=1",
			"pilot go-01 claude-opus-5-6 high rules=false repeat=1", "pilot ts-02 claude-opus-5-6 high rules=false repeat=1",
		))
	})

	It("then runs the two cells that the frozen plan chose, every repeat on every task with problems, and labels nothing (R64)", func() {
		s.useCells(nil)
		s.freezeOnce(decide("sonnet_rules", "opus_rules"))
		Expect(s.runner.Start(context.Background())).To(Succeed())
		runs := map[string]int{}
		for _, cell := range s.cells {
			if strings.HasPrefix(cell, "confirmatory") {
				runs[cell]++
			}
		}
		Expect(runs).To(HaveLen(2 * 4 * 2))
		Expect(runs).To(HaveEach(1))
		for cell := range maps.Keys(runs) {
			Expect(cell).To(ContainSubstring("rules=true"))
			Expect(cell).NotTo(ContainSubstring("-03"), "this task has no problems")
		}
		Expect(s.labels).To(BeEmpty())
		Expect(s.published("status.json")).To(ContainSubstring(`"done"`))
	})

	It("mixes models, tasks and repeats by the seed (R64)", func() {
		s.useCells(nil)
		s.freezeOnce(decide("sonnet_rules", "opus_rules"))
		Expect(s.runner.Start(context.Background())).To(Succeed())
		models := ""
		for _, cell := range s.cells {
			if strings.HasPrefix(cell, "confirmatory") {
				models += map[bool]string{true: "s", false: "o"}[strings.Contains(cell, "sonnet")]
			}
		}
		Expect(models).NotTo(BeElementOf(strings.Repeat("s", 8)+strings.Repeat("o", 8), strings.Repeat("o", 8)+strings.Repeat("s", 8)))
	})

	DescribeTable("waits while the frozen plan's choice is not one that the study can run (R64)", func(change func(map[string]any), reason string) {
		s.useCells(nil)
		ctx, stop := context.WithCancel(context.Background())
		s.onSleep = func(n int) {
			if n == 1 {
				s.freeze(change)
			} else {
				stop()
			}
		}
		Expect(s.runner.Start(ctx)).NotTo(Succeed())
		Expect(slices.ContainsFunc(s.cells, func(cell string) bool { return strings.HasPrefix(cell, "confirmatory") })).To(BeFalse())
		Expect(s.published("status.json")).To(ContainSubstring(reason))
	},
		Entry("undecided", nil, "main.cells"),
		Entry("a cell that is not in the draft", decide("sonnet_rules", "haiku_rules"), "main.cells"),
		Entry("two settings of the rules", decide("sonnet_rules", "opus_no-rules"), "main.cells"),
		Entry("one model twice", decide("sonnet_rules", "sonnet_rules"), "main.cells"),
		Entry("the stronger model first, which would turn the answer around", decide("opus_rules", "sonnet_rules"), "main.cells"),
		Entry("a question that is left out", func(p map[string]any) {
			decide("sonnet_rules", "opus_rules")(p)
			p["main"].(map[string]any)["questions"] = map[string]any{"complexity": "asked"}
		}, "main.questions"),
		Entry("another number of repeats", func(p map[string]any) {
			decide("sonnet_rules", "opus_rules")(p)
			p["main"].(map[string]any)["repeats"] = 3
		}, "main.repeats"),
	)

	It("does not start with a permission that leaves too few runs for the trial and the main runs (R64)", func() {
		c := newComputer()
		change := func(record map[string]any) {
			twoModels(record)
			record["caps"].(map[string]any)["trials"] = 6
		}
		s.useCells(nil)
		c.useDraft(s.draft, permissionRecord(change))
		Expect(c.check()).To(ContainSubstring("decision 15.15 leaves 6 trials, and the plan needs"))
	})

	It("does not start with a permission that leaves out a model of the plan (R64)", func() {
		c := newComputer()
		s.useCells(nil)
		c.useDraft(s.draft, permissionRecord(func(record map[string]any) {
			twoModels(record)
			record["models"] = record["models"].([]any)[:1]
		}))
		Expect(c.check()).To(ContainSubstring("claude-sonnet-5-6 at medium effort"))
	})

	It("passes the check with a permission that names both models (R64)", func() {
		c := newComputer()
		s.useCells(nil)
		c.useDraft(s.draft, permissionRecord(twoModels))
		Expect(c.check()).To(ContainSubstring("ok    Protocol draft"))
	})

	It("starts a new run where the computer still has one of the other study, and keeps that one (R75)", func() {
		c := newComputer()
		Expect(os.MkdirAll(filepath.Join(c.home, "state"), 0o700)).To(Succeed())
		c.writeHome(filepath.Join("state", "state.json"), `{"study": "hook-and-model", "frozen": {"sha256": "x", "commit": "y"}}`, 0o600)
		c.pulls = "[]"
		Expect(c.check()).To(ContainSubstring("FAIL  Pull request"), "the other study's accepted plan is not this one's")

		c.pulls = `[{"number": 77}]`
		begun := false
		c.host.Begin = func(context.Context, reviewhost.Ready) error { begun = true; return nil }
		Expect(c.host.Start(context.Background(), false)).To(Equal(0))
		Expect(begun).To(BeTrue())
		Expect(filepath.Join(c.home, "state", "state.json")).NotTo(BeAnExistingFile())
		Expect(filepath.Glob(filepath.Join(c.home, "earlier", "*", "state", "state.json"))).To(HaveLen(1), "put aside, and not deleted")
	})

	It("reads its plan, branch and records from places of its own (R64)", func() {
		first, second := reviewhost.FirstStudy, reviewhost.ModelStudy
		Expect(second.Draft).To(Equal("docs/evaluation/model-study/protocol.draft.json"))
		Expect(second.Frozen).To(Equal("eval/protocol/hook-and-model.json"))
		for _, pair := range [][2]string{{first.Draft, second.Draft}, {first.Frozen, second.Frozen}, {first.Branch, second.Branch}, {first.Results, second.Results}, {first.Records, second.Records}, {first.Prompts, second.Prompts}} {
			Expect(pair[0]).NotTo(Equal(pair[1]))
		}
	})
})
