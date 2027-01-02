package recordedblocks_test

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var (
	began        = time.Date(2027, 1, 1, 9, 30, 0, 0, time.UTC)
	protocolHash = strings.Repeat("c", 64)
	hashA        = strings.Repeat("a", 64)
	hashB        = strings.Repeat("b", 64)
	count        = reviewrecords.Known[int64]
	yes          = reviewrecords.Known(true)
	no           = reviewrecords.Known(false)
)

// spent is the usage of a process whose session had used nothing before it.
func spent(input, cacheWrite, cacheRead, output int64) reviewrecords.Tokens {
	return reviewrecords.Tokens{
		UncachedInput: count(input), CacheWrite: count(cacheWrite), CacheWrite1h: count(cacheWrite),
		CacheRead: count(cacheRead), Output: count(output),
	}
}

func process(role string, from, to time.Duration, before, total reviewrecords.Tokens) reviewrecords.Process {
	result := reviewrecords.Process{
		Role: role, StartedAt: began.Add(from), EndedAt: began.Add(to),
		Exit:  reviewrecords.Exit{Reason: "completed", Code: count(0)},
		Turns: count(1), Usage: []reviewrecords.ModelUsage{{Model: "m", SessionTotal: total, BeforeProcess: before}},
		Calls: []reviewrecords.Call{}, CoachRuns: []reviewrecords.CoachRun{}, ExpectedHookRuns: new(int),
	}
	if role == "act" || role == "review_and_act" {
		gap := count(1000)
		result.PromptCacheGapMS = &gap
	}
	return result
}

func recordOf(block, step string, processes ...reviewrecords.Process) reviewrecords.Record {
	record := reviewrecords.Record{
		SchemaVersion: "1", RunID: "review-1", Phase: "confirmatory",
		Protocol: reviewrecords.Protocol{ID: "coach-vs-blind-review", SHA256: protocolHash},
		BlockID:  block, Step: step, Repeat: 1, Attempt: 1,
		Task: reviewrecords.Task{ID: block, Language: "go", Origin: "synthetic", Source: "s", SHA256: hashA},
		Versions: reviewrecords.Versions{
			Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: strings.Repeat("9", 40), BinarySHA256: hashA},
			HookScriptSHA256: hashA, TypeScript: "7.0.2", GeneratorVersion: "1", Isolation: "docker", ImageSHA256: hashA,
			Solver:  reviewrecords.Solver{Name: "claude-code", Version: "1", Model: "m", Effort: "high"},
			Prompts: map[string]string{"act": hashA},
		},
		StartedAt: began, EndedAt: began.Add(time.Hour),
		Exit:      reviewrecords.Exit{Reason: "completed", Code: count(0)},
		Processes: append([]reviewrecords.Process{}, processes...),
		Trees:     []reviewrecords.Tree{{At: "review", SHA256: hashA, Diff: "+a\n"}, {At: "end", SHA256: hashA, Diff: "+b\n"}},
		Findings:  reviewrecords.Known([]reviewrecords.Finding{{At: began, Text: "{}"}}),
	}
	if strings.HasSuffix(step, "blind") {
		reviewer := "study_prompt"
		record.Reviewer = &reviewer
	}
	return record
}

type named struct {
	problem  string
	category bool
}

// gradesOf says that the arm named the given problems. p1 is inside coach's rules and p2 outside; both are there at
// the review, and only p2 at the end.
func gradesOf(findings ...named) reviewrecords.Grades {
	marks := []reviewrecords.FindingMark{}
	for i, finding := range findings {
		marks = append(marks, reviewrecords.FindingMark{Position: i + 1, Mark: "matched", Problem: &finding.problem, CategoryAgrees: &finding.category})
	}
	marks = append(marks, reviewrecords.FindingMark{Position: len(marks) + 1, Mark: "unconfirmed"})
	return reviewrecords.Grades{
		SchemaVersion: "1", Grading: 1, Detectors: map[string]string{},
		Problems: []reviewrecords.Problem{
			{ID: "p1", Class: "parameter_mutation", CoachRules: "inside", Present: map[string]reviewrecords.Measured[bool]{"review": yes, "end": no}},
			{ID: "p2", Class: "dropped_error", CoachRules: "outside", Present: map[string]reviewrecords.Measured[bool]{"review": yes, "end": yes}},
		},
		Findings: marks, RequestCompleted: yes, NothingBroken: no, NewProblems: count(0), IntegrityFlags: []string{},
	}
}

type graded struct {
	record reviewrecords.Record
	grades reviewrecords.Grades
}

// blockOf is one finished block. The hook starts 100 s into its session, runs for 5 s, and the session ends at 160 s.
func blockOf(id string) map[string]graded {
	hooked := process("author", 0, 160*time.Second, spent(0, 0, 0, 0), spent(110, 1100, 9000, 210))
	hooked.Calls = []reviewrecords.Call{
		{At: began.Add(50 * time.Second), Model: "m", Agent: "main", Tokens: spent(100, 1000, 5000, 200)},
		{At: began.Add(110 * time.Second), Model: "m", Agent: "main", Tokens: spent(10, 100, 4000, 10)},
	}
	*hooked.ExpectedHookRuns = 1
	hooked.CoachRuns = []reviewrecords.CoachRun{{Trigger: "hook", StartedAt: began.Add(100 * time.Second), DurationMS: count(5000), ExitCode: count(2), Output: "x"}}
	nothing := reviewrecords.Unknown[[]reviewrecords.Finding]("no_review")
	author := recordOf(id, "author", process("author", 0, 100*time.Second, spent(0, 0, 0, 0), spent(100, 1000, 5000, 200)))
	author.Findings = nothing
	withHook := recordOf(id, "author_with_hook", hooked)
	withHook.Findings = nothing
	return map[string]graded{
		"author":           {author, gradesOf()},
		"author_with_hook": {withHook, gradesOf(named{"p1", true})},
		"blind": {recordOf(id, "blind",
			process("review", 0, 200*time.Second, spent(0, 0, 0, 0), spent(300, 3000, 7000, 400)),
			process("act", 210*time.Second, 300*time.Second, spent(100, 1000, 5000, 200), spent(150, 1500, 15000, 300))), gradesOf(named{"p2", false})},
		"coach_hook_then_blind": {recordOf(id, "coach_hook_then_blind",
			process("review", 0, 50*time.Second, spent(0, 0, 0, 0), spent(1, 2, 3, 4)),
			process("act", 50*time.Second, 60*time.Second, spent(0, 0, 0, 0), spent(1, 2, 3, 4))), gradesOf(named{"p2", true})},
		"coach_tool": {recordOf(id, "coach_tool",
			process("review_and_act", 0, 30*time.Second, spent(100, 1000, 5000, 200), spent(120, 1100, 9000, 260))), gradesOf(named{"p1", true})},
		"coach_tool_then_blind": {recordOf(id, "coach_tool_then_blind",
			process("review", 0, 20*time.Second, spent(0, 0, 0, 0), spent(1, 1, 1, 1)),
			process("act", 20*time.Second, 30*time.Second, spent(0, 0, 0, 0), spent(1, 1, 1, 1))), gradesOf()},
	}
}

func save(dir string, block map[string]graded) {
	GinkgoHelper()
	for _, each := range block {
		data, err := reviewrecords.Encode(each.record)
		Expect(err).NotTo(HaveOccurred())
		name := each.record.Name()
		Expect(os.WriteFile(filepath.Join(dir, name+".json"), data, 0o600)).To(Succeed())
		saveGrades(dir, name, reviewrecords.SHA256(data), each.grades)
	}
}

func saveGrades(dir, name, hash string, grades reviewrecords.Grades) {
	GinkgoHelper()
	grades.Record, grades.RecordSHA256 = name, hash
	data, err := reviewrecords.EncodeGrades(grades)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(dir, name+".grades."+string(rune('0'+grades.Grading))+".json"), data, 0o600)).To(Succeed())
}
