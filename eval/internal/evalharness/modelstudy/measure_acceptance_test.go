package modelstudy_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/modelstudy"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const (
	someHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	planText = `{
  "cells": [{"id": "sonnet_rules", "model": "claude-sonnet-5-6", "rules": true}],
  "trial": {"tasks": ["go-01"], "cells": ["sonnet_rules"], "least_left": 4, "fewest_tasks": 6},
  "main": {"cells": ["undecided", "undecided"], "tasks": 20, "repeats": 5},
  "judging": {"stronger": "claude-opus-5-6", "cheaper": "claude-sonnet-5-6", "need_rules": [], "problems_margin": 0.1, "complexity_margin": 1.1, "level": 0.975, "fewest_repeats": 3},
  "prices_per_million_tokens": {"claude-sonnet-5-6": {"input": 2, "cache_write_5m": 2.5, "cache_write_1h": 4, "cache_read": 0.1, "output": 10}}
}`
)

func sampleTokens(million int64) reviewrecords.Tokens {
	some, none := reviewrecords.Known(million*1_000_000), reviewrecords.Known[int64](0)
	return reviewrecords.Tokens{UncachedInput: none, CacheWrite: some, CacheWrite1h: some, CacheRead: none, Output: none}
}

// oneSession is a session on go-01 that had one call of a million tokens before the hook, which ran after 60 seconds,
// and one after it. The agent solved the task only after the hook.
func oneSession(task reviewtasks.Task, hookRan bool) reviewrecords.Record {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	Expect(task.Build(GinkgoT().Context(), dir, reviewtasks.Variant{Solution: true})).To(Succeed())
	var diff bytes.Buffer
	for _, args := range [][]string{{"add", "--all", "--intent-to-add"}, {"diff", "--binary", "--full-index", "HEAD"}} {
		command := exec.Command("git", append([]string{"-C", dir}, args...)...)
		command.Stdout = &diff
		Expect(command.Run()).To(Succeed())
	}
	started := time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC)
	exit := reviewrecords.Exit{Reason: "completed", Code: reviewrecords.Known[int64](0)}
	runs := 1
	process := reviewrecords.Process{
		Role: "author", StartedAt: started, EndedAt: started.Add(90 * time.Second), Exit: exit, Turns: reviewrecords.Known[int64](2),
		Usage: []reviewrecords.ModelUsage{{Model: "claude-sonnet-5-6", SessionTotal: sampleTokens(2), BeforeProcess: sampleTokens(0)}},
		Calls: []reviewrecords.Call{
			{At: started.Add(time.Second), Model: "claude-sonnet-5-6", Agent: "main", Tokens: sampleTokens(1)},
			{At: started.Add(70 * time.Second), Model: "claude-sonnet-5-6", Agent: "main", Tokens: sampleTokens(1)},
		},
		ExpectedHookRuns: &runs,
		CoachRuns: []reviewrecords.CoachRun{{
			Trigger: "hook", StartedAt: started.Add(60 * time.Second), DurationMS: reviewrecords.Known[int64](10), ExitCode: reviewrecords.Known[int64](0),
		}},
	}
	record := reviewrecords.Record{
		SchemaVersion: "1", RunID: "sample", Phase: "pilot", Protocol: reviewrecords.Protocol{ID: "sample", SHA256: reviewrecords.SHA256([]byte(planText))},
		BlockID: "go-01_sonnet_rules", Step: "author_with_hook", Repeat: 1, Attempt: 1,
		Task: reviewrecords.Task{ID: "go-01", Language: "go", Origin: "synthetic", Source: "sample", SHA256: someHash},
		Versions: reviewrecords.Versions{
			Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: someHash[:40], BinarySHA256: someHash},
			HookScriptSHA256: someHash, TypeScript: "7.0.2", GeneratorVersion: "1", Isolation: "docker", ImageSHA256: someHash,
			Solver:  reviewrecords.Solver{Name: "claude-code", Version: "2", Model: "claude-sonnet-5-6", Effort: "medium"},
			Prompts: map[string]string{"author": someHash},
		},
		StartedAt: started, EndedAt: started.Add(2 * time.Minute), Exit: exit, Processes: []reviewrecords.Process{process},
		Trees:    []reviewrecords.Tree{{At: "review", SHA256: strings.Repeat("a", 64), Diff: ""}, {At: "end", SHA256: strings.Repeat("b", 64), Diff: diff.String()}},
		Findings: reviewrecords.Unknown[[]reviewrecords.Finding]("no_findings_list"),
	}
	if !hookRan {
		record.Processes[0].CoachRuns, record.Trees = []reviewrecords.CoachRun{}, record.Trees[1:]
	}
	return record
}

var _ = Describe("coach-eval model-measure", func() {
	tasks := filepath.Join("..", "..", "..", "fixtures", "review")
	type place struct{ records, held, plan, out string }
	newPlace := func() place {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		at := place{filepath.Join(dir, "records"), filepath.Join(dir, "held"), filepath.Join(dir, "plan.json"), filepath.Join(dir, "sessions.json")}
		Expect(os.WriteFile(at.plan, []byte(planText), 0o600)).To(Succeed())
		return at
	}
	session := func(hookRan bool) reviewrecords.Record {
		GinkgoHelper()
		task, err := reviewtasks.Load(filepath.Join(tasks, "go", "go-01"))
		Expect(err).NotTo(HaveOccurred())
		return oneSession(task, hookRan)
	}
	save := func(at place, record reviewrecords.Record) string {
		GinkgoHelper()
		receipt, err := reviewrecords.Store{Dir: at.records, HeldDir: at.held, Known: []string{"sample-host"}}.Write(record)
		Expect(err).NotTo(HaveOccurred())
		return receipt.Path
	}
	// grade says that p1 was there before the hook and not at the end.
	grade := func(at place, record reviewrecords.Record, path string) {
		GinkgoHelper()
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		yes := reviewrecords.Known(true)
		_, err = reviewrecords.Store{Dir: at.records, HeldDir: at.held, Known: []string{"sample-host"}}.WriteGrades(reviewrecords.Grades{
			SchemaVersion: "1", Record: record.Name(), RecordSHA256: reviewrecords.SHA256(data), Grading: 1, Detectors: map[string]string{"review-grade": "1"},
			Problems: []reviewrecords.Problem{{ID: "p1", Class: "parameter_mutation", CoachRules: "inside", Present: map[string]reviewrecords.Measured[bool]{"review": yes, "end": reviewrecords.Known(false)}}},
			Findings: []reviewrecords.FindingMark{}, RequestCompleted: yes, NothingBroken: yes, NewProblems: reviewrecords.Known[int64](0), IntegrityFlags: []string{},
			BeforeHook: &reviewrecords.BeforeHook{RequestCompleted: reviewrecords.Known(false), NothingBroken: yes, NewProblems: reviewrecords.Known[int64](0)},
		})
		Expect(err).NotTo(HaveOccurred())
	}
	run := func(at place, more ...string) (int, string, modelstudy.Measurements) {
		GinkgoHelper()
		var stdout, stderr bytes.Buffer
		args := append([]string{"--plan", at.plan, "--tasks", tasks, "--records", at.records, "--quality-tools", "../../../model-study/quality", "--out", at.out}, more...)
		code := modelstudy.MeasureCommand(args, &stdout, &stderr)
		var made modelstudy.Measurements
		if code == 0 {
			data, err := os.ReadFile(at.out)
			Expect(err).NotTo(HaveOccurred())
			Expect(json.Unmarshal(data, &made)).To(Succeed())
		}
		return code, stderr.String(), made
	}
	measured := func(hookRan bool, more ...string) []modelstudy.Session {
		GinkgoHelper()
		at, record := newPlace(), session(hookRan)
		grade(at, record, save(at, record))
		code, problem, made := run(at, more...)
		Expect(code).To(Equal(0), problem)
		Expect(made.LeftOut).To(BeEmpty())
		Expect(made.Sessions).To(HaveLen(1))
		return made.Sessions
	}

	It("gives problems, complexity, time, tokens and dollars of both states (R69)", func() {
		got := measured(true)[0]

		Expect(got.Cell).To(Equal("sonnet_rules"))
		Expect(got.Before.Problems[0].Left).To(HaveValue(BeTrue()))
		Expect(got.End.Problems[0].Left).To(HaveValue(BeFalse()))
		Expect(got.Before.RequestCompleted).To(HaveValue(BeFalse()))
		Expect(got.End.RequestCompleted).To(HaveValue(BeTrue()))
		Expect(got.Before.Seconds).To(HaveValue(Equal(60.0)))
		Expect(got.End.Seconds).To(HaveValue(Equal(90.0)))
		Expect(got.Before.Dollars).To(HaveValue(Equal(4.0)))
		Expect(got.End.Dollars).To(HaveValue(Equal(8.0)))
		Expect(got.Before.Quality.Functions).To(BeZero(), "nothing differs from the committed start")
		Expect(got.End.Quality.Functions).To(BeNumerically(">", 0))
		Expect(got.Before.Tree).NotTo(Equal(got.End.Tree))
	})

	It("measures nothing after the hook when that may not be seen yet (R69)", func() {
		got := measured(true, "--before-hook-only")[0]

		Expect(got.End).To(Equal(modelstudy.State{}))
		Expect(got.HookRan).To(BeFalse(), "whether it did anything is not said")
		Expect(got.Before.Dollars).To(HaveValue(Equal(4.0)))
	})

	It("takes the end as the state without the hook when the hook never ran (R69)", func() {
		got := measured(false)[0]

		Expect(got.HookRan).To(BeFalse())
		Expect(got.Before.Quality).To(Equal(got.End.Quality))
		Expect(got.Before.Problems).To(Equal(got.End.Problems))
		Expect(got.Before.Dollars).To(Equal(got.End.Dollars))
	})

	It("names the cell of sessions from a study without cells (R69)", func() {
		Expect(measured(true, "--cell", "opus_rules")[0].Cell).To(Equal("opus_rules"))
	})

	const block = "go-01_sonnet_rules.1"

	It("names a planned session without a record (R73)", func() {
		at := newPlace()
		Expect(os.WriteFile(at.plan, []byte(strings.Replace(planText, `"tasks": ["go-01"]`, `"tasks": ["go-01", "ts-03"]`, 1)), 0o600)).To(Succeed())
		record := session(true)
		data, err := os.ReadFile(at.plan)
		Expect(err).NotTo(HaveOccurred())
		record.Protocol.SHA256 = reviewrecords.SHA256(data)
		grade(at, record, save(at, record))

		_, problem, made := run(at)

		Expect(problem).To(BeEmpty())
		Expect(made.Sessions).To(HaveLen(1))
		Expect(made.LeftOut).To(Equal([]modelstudy.LeftOut{{Session: "ts-03_sonnet_rules.1", Reason: "no_record"}}))
	})

	It("refuses a record that nobody graded (R73)", func() {
		at := newPlace()
		save(at, session(true))

		code, problem, _ := run(at)

		Expect(code).NotTo(Equal(0))
		Expect(problem).To(ContainSubstring("not graded"))
	})

	It("leaves out a session that a fault of the runner ended, and says so (R73)", func() {
		at, record := newPlace(), session(true)
		record.Exit = reviewrecords.Exit{Reason: "harness_error", Code: reviewrecords.Unknown[int64]("harness_error")}
		grade(at, record, save(at, record))

		_, _, made := run(at)

		Expect(made.Sessions).To(BeEmpty())
		Expect(made.LeftOut).To(Equal([]modelstudy.LeftOut{{Session: block, Reason: "harness_error"}}))
	})

	It("names a held-back record, and measures it where it can be read (R73)", func() {
		at, record := newPlace(), session(true)
		record.Trees[1].Diff += "\n# sample-host\n"
		path := save(at, record)
		Expect(path).To(HavePrefix(at.held))
		grade(at, record, path)

		_, _, made := run(at)
		Expect(made.LeftOut).To(Equal([]modelstudy.LeftOut{{Session: block, Reason: "held_back"}}))

		_, problem, made := run(at, "--held", at.held)
		Expect(problem).To(BeEmpty())
		Expect(made.Sessions).To(HaveLen(1))
	})
})
