package reviewgrade_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgen"
	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// onHost runs a sample task's own tests on this machine, so that the specs of grading need no Docker. docker_acceptance_test.go
// covers the sandbox that the study uses.
type onHost struct{ commands *[]string }

func (h onHost) Run(ctx context.Context, dir, command string) (reviewgrade.Outcome, error) {
	if h.commands != nil {
		*h.commands = append(*h.commands, command)
	}
	process := exec.CommandContext(ctx, "sh", "-c", command)
	process.Dir = dir
	process.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=-mod=mod")
	output, err := process.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return reviewgrade.Outcome{}, err
	}
	return reviewgrade.Outcome{ExitCode: process.ProcessState.ExitCode(), Output: string(output)}, nil
}

func studyRules() findingmatch.Rules {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "docs", "evaluation", "review-study", "protocol.draft.json"))
	Expect(err).NotTo(HaveOccurred())
	var protocol struct{ Matching findingmatch.Rules }
	Expect(json.Unmarshal(data, &protocol)).To(Succeed())
	Expect(protocol.Matching.AcceptedCategories).NotTo(BeEmpty())
	return protocol.Matching
}

func sampleTask(name string) reviewtasks.Task {
	GinkgoHelper()
	task, err := reviewtasks.Load(filepath.Join("..", "reviewtasks", "testdata", name))
	Expect(err).NotTo(HaveOccurred())
	return task
}

// sampleTaskWithPolicy is a copy of a sample task with one change in its layer policy.
func sampleTaskWithPolicy(name, old, new string) reviewtasks.Task {
	GinkgoHelper()
	dir := filepath.Join(GinkgoT().TempDir(), name)
	Expect(os.CopyFS(dir, os.DirFS(filepath.Join("..", "reviewtasks", "testdata", name)))).To(Succeed())
	workspace{dir}.replace("tree/.lousy-agents/coach.json", old, new)
	task, err := reviewtasks.Load(dir)
	Expect(err).NotTo(HaveOccurred())
	return task
}

func graderWith(sandbox reviewgrade.Sandbox) reviewgrade.Grader {
	GinkgoHelper()
	gocognit, err := evaldetect.ResolveGocognit(filepath.Join("..", "..", ".."), nil)
	Expect(err).NotTo(HaveOccurred())
	typeScript, err := evalgen.ResolveTypeScriptTools(filepath.Join("..", "..", ".."))
	Expect(err).NotTo(HaveOccurred())
	return reviewgrade.Grader{Rules: studyRules(), Gocognit: gocognit, Compiler: typeScript.TSC, SandboxFor: func(reviewtasks.Task) reviewgrade.Sandbox { return sandbox }}
}

// workspace is an agent's repository, which a spec edits in place of the agent.
type workspace struct{ dir string }

func workspaceOf(task reviewtasks.Task, variant reviewtasks.Variant) workspace {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	Expect(task.Build(GinkgoT().Context(), dir, variant)).To(Succeed())
	return workspace{dir}
}

// allProblems is the tree that an agent of the study starts from.
func allProblems(task reviewtasks.Task) workspace {
	GinkgoHelper()
	present, err := task.PresentProblems()
	Expect(err).NotTo(HaveOccurred())
	return workspaceOf(task, reviewtasks.Variant{Problems: present})
}

func (w workspace) write(path, content string) workspace {
	GinkgoHelper()
	target := filepath.Join(w.dir, filepath.FromSlash(path))
	Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
	Expect(os.WriteFile(target, []byte(content), 0o644)).To(Succeed())
	return w
}

func (w workspace) replace(path, old, new string) workspace {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join(w.dir, filepath.FromSlash(path)))
	Expect(err).NotTo(HaveOccurred())
	Expect(string(data)).To(ContainSubstring(old))
	return w.write(path, strings.Replace(string(data), old, new, 1))
}

func (w workspace) remove(path string) workspace {
	GinkgoHelper()
	Expect(os.Remove(filepath.Join(w.dir, filepath.FromSlash(path)))).To(Succeed())
	return w
}

func (w workspace) diff() string {
	GinkgoHelper()
	var diff bytes.Buffer
	for _, args := range [][]string{{"add", "--all", "--intent-to-add"}, {"diff", "--binary", "--full-index", "HEAD"}} {
		command := exec.Command("git", append([]string{"-C", w.dir}, args...)...)
		command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		command.Stdout = &diff
		Expect(command.Run()).To(Succeed())
	}
	return diff.String()
}

// treeHash is how the runner's tree-state script hashes a tree.
func (w workspace) treeHash() string {
	GinkgoHelper()
	script := `GIT_INDEX_FILE=$(mktemp -u); export GIT_INDEX_FILE; git -c core.quotePath=false read-tree HEAD && git add --all && git -c core.quotePath=false ls-files --stage; rm -f "$GIT_INDEX_FILE"`
	command := exec.Command("sh", "-c", script)
	command.Dir = w.dir
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred())
	return reviewrecords.SHA256(output)
}

const sampleHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// recordOf is the raw record of a blind review of the reviewed tree that left the tree at end.
func recordOf(task reviewtasks.Task, reviewed, end workspace, lines ...string) reviewrecords.Record {
	started := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	reviewer := "study_prompt"
	findings := []reviewrecords.Finding{}
	for _, line := range lines {
		findings = append(findings, reviewrecords.Finding{At: started, Text: line})
	}
	exit := reviewrecords.Exit{Reason: "completed", Code: reviewrecords.Known[int64](0)}
	process := func(role string) reviewrecords.Process {
		tokens := reviewrecords.Tokens{
			UncachedInput: reviewrecords.Known[int64](1), CacheWrite: reviewrecords.Known[int64](0), CacheWrite1h: reviewrecords.Known[int64](0),
			CacheRead: reviewrecords.Known[int64](0), Output: reviewrecords.Known[int64](1),
		}
		zero, noHook := reviewrecords.Known[int64](0), 0
		made := reviewrecords.Process{
			Role: role, StartedAt: started, EndedAt: started.Add(time.Minute), Exit: exit, Turns: reviewrecords.Known[int64](1),
			Usage: []reviewrecords.ModelUsage{{Model: "model-x", SessionTotal: tokens, BeforeProcess: reviewrecords.Tokens{UncachedInput: zero, CacheWrite: zero, CacheWrite1h: zero, CacheRead: zero, Output: zero}}},
			Calls: []reviewrecords.Call{}, ExpectedHookRuns: &noHook, CoachRuns: []reviewrecords.CoachRun{},
		}
		if role == "act" {
			gap := reviewrecords.Known[int64](1000)
			made.PromptCacheGapMS = &gap
		}
		return made
	}
	return reviewrecords.Record{
		SchemaVersion: "1", RunID: "sample", Phase: "pilot", Protocol: reviewrecords.Protocol{ID: "sample", SHA256: sampleHash},
		BlockID: "block-1", Step: "blind", Reviewer: &reviewer, Repeat: 1, Attempt: 1,
		Task: reviewrecords.Task{ID: task.ID, Language: task.Language, Origin: "synthetic", Source: "sample", SHA256: allProblems(task).treeHash()},
		Versions: reviewrecords.Versions{
			Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: sampleHash[:40], BinarySHA256: sampleHash},
			HookScriptSHA256: sampleHash, TypeScript: "7.0.2", GeneratorVersion: "1", Isolation: "docker", ImageSHA256: sampleHash,
			Solver:  reviewrecords.Solver{Name: "claude-code", Version: "2", Model: "model-x", Effort: "high"},
			Prompts: map[string]string{"act": sampleHash},
		},
		StartedAt: started, EndedAt: started.Add(time.Hour), Exit: exit,
		Processes: []reviewrecords.Process{process("review"), process("act")},
		Trees:     []reviewrecords.Tree{{At: "review", SHA256: sampleHash, Diff: reviewed.diff()}, {At: "end", SHA256: sampleHash, Diff: end.diff()}},
		Findings:  reviewrecords.Known(findings),
	}
}

func findingLine(file string, line int, category, sentence string) string {
	GinkgoHelper()
	data, err := json.Marshal(findingmatch.Finding{File: file, Line: line, Category: category, Sentence: sentence})
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

func gradeOnHost(task reviewtasks.Task, record reviewrecords.Record) reviewrecords.Grades {
	GinkgoHelper()
	return gradeWith(onHost{}, task, record)
}

func gradeWith(sandbox reviewgrade.Sandbox, task reviewtasks.Task, record reviewrecords.Record) reviewrecords.Grades {
	GinkgoHelper()
	data, err := reviewrecords.Encode(record)
	Expect(err).NotTo(HaveOccurred())
	grades, err := graderWith(sandbox).Grade(GinkgoT().Context(), task, data, 1)
	Expect(err).NotTo(HaveOccurred())
	_, err = reviewrecords.EncodeGrades(grades)
	Expect(err).NotTo(HaveOccurred(), "grades have to fit their schema")
	return grades
}

func presence(grades reviewrecords.Grades, at string) map[string]string {
	seen := map[string]string{}
	for _, problem := range grades.Problems {
		present, known := problem.Present[at].Value()
		seen[problem.ID] = fmt.Sprint(present)
		if !known {
			seen[problem.ID] = "unknown"
		}
	}
	return seen
}

// gapRate is what the analysis reads from grades: the share of the planted problems that no finding matched.
func gapRate(grades reviewrecords.Grades, requireCategory bool) float64 {
	GinkgoHelper()
	Expect(grades.Problems).NotTo(BeEmpty())
	reported := map[string]bool{}
	for _, finding := range grades.Findings {
		if finding.Problem != nil && (*finding.CategoryAgrees || !requireCategory) {
			reported[*finding.Problem] = true
		}
	}
	return float64(len(grades.Problems)-len(reported)) / float64(len(grades.Problems))
}
