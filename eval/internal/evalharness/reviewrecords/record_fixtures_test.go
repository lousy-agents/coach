package reviewrecords_test

import (
	"encoding/json"
	"strings"
	"time"

	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var (
	startedAt = time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC)
	hashA     = strings.Repeat("a", 64)
	known     = reviewrecords.Known[int64]
)

// parentOf is what each step continues, as design section 3 builds the arms.
var parentOf = map[string]string{
	"S0": "", "S1": "", "none": "S0", "blind": "S0", "coach_tool": "S0", "self_review": "S0",
	"coach_hook": "S1", "coach_hook_then_blind": "S1", "coach_tool_then_blind": "coach_tool",
}

var rolesOf = map[string][]string{
	"S0": {"request_1", "request_2"}, "S1": {"request_1", "request_2"}, "none": {}, "coach_hook": {},
	"blind": {"review", "act"}, "coach_hook_then_blind": {"review", "act"}, "coach_tool_then_blind": {"review", "act"},
	"coach_tool": {"review_and_act"}, "self_review": {"review_and_act"},
}

func tokens(input, cacheWrite, cacheRead, output int64) reviewrecords.Tokens {
	return reviewrecords.Tokens{
		Input: known(input), CacheWrite: known(cacheWrite), CacheWrite1h: known(cacheWrite),
		CacheRead: known(cacheRead), Output: known(output),
	}
}

func processFor(role string) reviewrecords.Process {
	first := tokens(12, 340, 5600, 78)
	process := reviewrecords.Process{
		Role: role, StartedAt: startedAt, EndedAt: startedAt.Add(time.Minute),
		Exit:         reviewrecords.Exit{Reason: "completed", Status: known(0)},
		Turns:        known(1),
		BuildCache:   reviewrecords.BuildCache{State: "warm", SHA256: hashA},
		FirstRequest: first,
		Usage:        []reviewrecords.ModelUsage{{Model: "model-x", Cumulative: first, Inherited: tokens(0, 0, 0, 0)}},
		Calls:        []reviewrecords.Call{{At: startedAt, Model: "model-x", Agent: "main", Tokens: first}},
		CoachRuns:    []reviewrecords.CoachRun{},
	}
	if role != "request_1" && role != "review" {
		process.Continues = &reviewrecords.Continuation{Step: "S0", Attempt: 1, GapMS: known(61000)}
	}
	return process
}

// recordFor is a valid record of one step.
func recordFor(step string) reviewrecords.Record {
	record := reviewrecords.Record{
		SchemaVersion: "1", RunID: "review-1", Phase: "pilot",
		Protocol: reviewrecords.Protocol{ID: "coach-vs-blind-review", SHA256: hashA},
		BlockID:  "go-007", Step: step, Attempt: 1,
		Task: reviewrecords.Task{ID: "task-7", Language: "go", Kind: "generated", Cluster: "program-7", SHA256: hashA},
		Pins: reviewrecords.Pins{
			Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: strings.Repeat("9", 40), BinarySHA256: hashA},
			HookScriptSHA256: hashA, TypeScript: "7.0.2", GeneratorVersion: "1", Isolation: "docker_sandbox", ImageSHA256: hashA,
			Solver:    reviewrecords.Solver{Name: "claude-code", Version: "2.1.332", Model: "model-x", Effort: "high"},
			Prompts:   map[string]string{"act": hashA},
			Detectors: map[string]string{"gocognit": "v1.3.0"},
		},
		StartedAt: startedAt, EndedAt: startedAt.Add(time.Hour),
		Exit:      reviewrecords.Exit{Reason: "completed", Status: known(0)},
		Processes: []reviewrecords.Process{},
		Trees:     []reviewrecords.Tree{{At: "end", SHA256: hashA, Diff: "+func Total() int { return 0 }\n"}},
		Findings:  []reviewrecords.Finding{},
		Grades: reviewrecords.Grades{
			Problems: []reviewrecords.Problem{{
				ID: "p1", Class: "dropped_error", Side: "outside",
				Present: map[string]reviewrecords.Measured[bool]{"end": reviewrecords.Known(true)},
			}},
			RequestCompleted: reviewrecords.Known(true), NothingBroken: reviewrecords.Known(false), NewProblems: known(0),
		},
	}
	if parent := parentOf[step]; parent != "" {
		record.Parent = &reviewrecords.Parent{Step: parent, Attempt: 1, SnapshotSHA256: hashA}
	}
	for _, role := range rolesOf[step] {
		record.Processes = append(record.Processes, processFor(role))
	}
	return record
}

type document = map[string]any

// edited is the encoded record of a step after edit changed its JSON.
func edited(step string, edit func(document)) []byte {
	data, err := reviewrecords.Encode(recordFor(step))
	Expect(err).NotTo(HaveOccurred())
	var doc document
	Expect(json.Unmarshal(data, &doc)).To(Succeed())
	edit(doc)
	data, err = json.Marshal(doc)
	Expect(err).NotTo(HaveOccurred())
	return data
}

// at walks object keys and array indexes to a nested object.
func at(value any, path ...any) document {
	for _, step := range path {
		switch key := step.(type) {
		case string:
			value = value.(document)[key]
		case int:
			value = value.([]any)[key]
		}
	}
	return value.(document)
}
