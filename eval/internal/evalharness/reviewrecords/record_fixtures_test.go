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

// rolesOf lists the processes of each step, as design section 3 builds the arms.
var rolesOf = map[string][]string{
	"author": {"author"}, "author_with_hook": {"author"}, "none": {}, "coach_hook": {},
	"blind": {"review", "act"}, "coach_hook_then_blind": {"review", "act"}, "coach_tool_then_blind": {"review", "act"},
	"coach_tool": {"review_and_act"},
}

func tokens(input, cacheWrite, cacheRead, output int64) reviewrecords.Tokens {
	return reviewrecords.Tokens{
		UncachedInput: known(input), CacheWrite: known(cacheWrite), CacheWrite1h: known(cacheWrite),
		CacheRead: known(cacheRead), Output: known(output),
	}
}

func processFor(role string) reviewrecords.Process {
	total, none := tokens(12, 340, 5600, 78), tokens(0, 0, 0, 0)
	process := reviewrecords.Process{
		Role: role, StartedAt: startedAt, EndedAt: startedAt.Add(time.Minute),
		Exit:      reviewrecords.Exit{Reason: "completed", Code: known(0)},
		Turns:     known(1),
		Usage:     []reviewrecords.ModelUsage{{Model: "model-x", SessionTotal: total, BeforeProcess: none}},
		Calls:     []reviewrecords.Call{{At: startedAt, Model: "model-x", Agent: "main", Tokens: total}},
		CoachRuns: []reviewrecords.CoachRun{},

		ExpectedHookRuns: new(int),
	}
	if role == "act" || role == "review_and_act" {
		gap := known(61000)
		process.PromptCacheGapMS = &gap
		process.Usage[0].BeforeProcess = tokens(5, 200, 1000, 40)
	}
	return process
}

// recordFor is a valid record of one step.
func recordFor(step string) reviewrecords.Record {
	record := reviewrecords.Record{
		SchemaVersion: "1", RunID: "review-1", Phase: "pilot",
		Protocol: reviewrecords.Protocol{ID: "coach-vs-blind-review", SHA256: hashA},
		BlockID:  "go-007", Step: step, Repeat: 1, Attempt: 1,
		Task: reviewrecords.Task{ID: "task-7", Language: "go", Origin: "synthetic", Source: "program-7", SHA256: hashA},
		Versions: reviewrecords.Versions{
			Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: strings.Repeat("9", 40), BinarySHA256: hashA},
			HookScriptSHA256: hashA, TypeScript: "7.0.2", GeneratorVersion: "1", Isolation: "docker_sandbox", ImageSHA256: hashA,
			Solver:  reviewrecords.Solver{Name: "claude-code", Version: "2.1.332", Model: "model-x", Effort: "high"},
			Prompts: map[string]string{"act": hashA},
		},
		StartedAt: startedAt, EndedAt: startedAt.Add(time.Hour),
		Exit:      reviewrecords.Exit{Reason: "completed", Code: known(0)},
		Processes: []reviewrecords.Process{},
		Trees:     []reviewrecords.Tree{{At: "end", SHA256: hashA, Diff: "+func Total() int { return 0 }\n"}},
		Findings:  reviewrecords.Known([]reviewrecords.Finding{}),
	}
	if step != "author" && step != "none" && step != "coach_hook" {
		record.Trees = append(record.Trees, reviewrecords.Tree{At: "review", SHA256: hashA, Diff: "+a\n"})
	}
	if strings.HasSuffix(step, "blind") {
		reviewer := "study_prompt"
		record.Reviewer = &reviewer
	}
	for _, role := range rolesOf[step] {
		record.Processes = append(record.Processes, processFor(role))
	}
	return record
}

// gradesFor is a valid grading of recordFor("blind").
func gradesFor() reviewrecords.Grades {
	problem, agrees := "p1", true
	return reviewrecords.Grades{
		SchemaVersion: "1", Record: "go-007.blind.study_prompt.1.1", RecordSHA256: hashA, Grading: 1,
		Detectors: map[string]string{"gocognit": "v1.3.0"},
		Problems: []reviewrecords.Problem{{
			ID: "p1", Class: "dropped_error", CoachRules: "outside",
			Present: map[string]reviewrecords.Measured[bool]{"review": reviewrecords.Known(true), "end": reviewrecords.Unknown[bool]("not_run")},
		}},
		Findings: []reviewrecords.FindingMark{
			{Position: 1, Mark: "matched", Problem: &problem, CategoryAgrees: &agrees},
			{Position: 2, Mark: "pre_existing"},
			{Position: 3, Mark: "unconfirmed"},
		},
		RequestCompleted: reviewrecords.Known(true), NothingBroken: reviewrecords.Known(false), NewProblems: known(0),
		IntegrityFlags: []string{},
	}
}

type document = map[string]any

// edited is the encoded record of a step after edit changed its JSON.
func edited(step string, edit func(document)) []byte {
	return editedJSON(reviewrecords.Encode(recordFor(step)))(edit)
}

func editedJSON(data []byte, err error) func(func(document)) []byte {
	Expect(err).NotTo(HaveOccurred())
	return func(edit func(document)) []byte {
		var doc document
		Expect(json.Unmarshal(data, &doc)).To(Succeed())
		edit(doc)
		changed, err := json.Marshal(doc)
		Expect(err).NotTo(HaveOccurred())
		return changed
	}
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
