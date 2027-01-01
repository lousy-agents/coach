package reviewscan

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// Scan is what coach reports by itself on every confirmatory task.
type Scan struct {
	SchemaVersion  string              `json:"schema_version"`
	ProtocolStatus string              `json:"protocol_status"`
	Coach          Coach               `json:"coach"`
	TypeScript     string              `json:"typescript"`
	Languages      map[string]Language `json:"languages"`
}

type Coach struct {
	Version      string `json:"version"`
	Commit       string `json:"commit"`
	BinarySHA256 string `json:"binary_sha256"`
}

type Language struct {
	Tasks []Task `json:"tasks"`
}

// Task holds the time of the first scan, with empty caches, and of a second one right after it.
type Task struct {
	Task     string    `json:"task"`
	Origin   string    `json:"origin"`
	ColdMS   int64     `json:"cold_ms"`
	WarmMS   int64     `json:"warm_ms"`
	Problems []Problem `json:"problems"`
	Clean    Clean     `json:"clean"`
}

// Problem is Reported when a finding is in its place, and of the SameKind when the finding's category fits as well.
type Problem struct {
	ID       string   `json:"id"`
	Class    string   `json:"class"`
	Inside   bool     `json:"inside"`
	Reported bool     `json:"reported"`
	SameKind bool     `json:"same_kind"`
	Rules    []string `json:"rules"`
}

// Clean is the same program with every problem written correctly. Excused has the findings at a place where an
// independent tool found something before anything was planted, whatever kind of problem either names.
type Clean struct {
	Flags   []Flag `json:"flags"`
	Excused []Flag `json:"excused"`
}

type Flag struct {
	Rule    string `json:"rule"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type scanner struct {
	coach       string
	nodeModules string
	reports     string
	rules       findingmatch.Rules
}

func (s scanner) scan(ctx context.Context, task reviewtasks.Task) (Task, error) {
	work, err := os.MkdirTemp("", "review-scan-")
	if err != nil {
		return Task{}, err
	}
	defer os.RemoveAll(work)
	key, err := task.Key()
	if err != nil {
		return Task{}, err
	}
	result := Task{Task: task.ID, Origin: task.Source, Problems: []Problem{}, Clean: Clean{}}
	var planted []string
	for _, problem := range key.Problems {
		planted = append(planted, problem.ID)
	}
	home := filepath.Join(work, "home")
	first, err := s.reportOn(ctx, task, reviewtasks.Variant{Problems: planted}, filepath.Join(work, "planted"), home)
	if err != nil {
		return Task{}, err
	}
	if err := s.keep(task.ID+".planted.json", first.json); err != nil {
		return Task{}, err
	}
	again, err := s.run(ctx, filepath.Join(work, "planted"), home)
	if err != nil {
		return Task{}, err
	}
	result.ColdMS, result.WarmMS = first.milliseconds, again.milliseconds
	if result.Problems, err = s.named(key, first.json); err != nil {
		return Task{}, err
	}
	clean := filepath.Join(work, "clean")
	correct, err := s.reportOn(ctx, task, reviewtasks.Variant{}, clean, home)
	if err != nil {
		return Task{}, err
	}
	if err := s.keep(task.ID+".clean.json", correct.json); err != nil {
		return Task{}, err
	}
	located, err := carried(key, filepath.Join(work, "planted"), clean)
	if err != nil {
		return Task{}, err
	}
	result.Clean, err = s.flagged(key, located, correct.json)
	return result, err
}

func (s scanner) named(key evalmanifest.ReviewKey, report []byte) ([]Problem, error) {
	_, rules, marks, err := s.marks(key, findingmatch.Unchanged, report)
	if err != nil {
		return nil, err
	}
	problems := []Problem{}
	for _, planted := range key.Problems {
		problem := Problem{ID: planted.ID, Class: planted.Class, Inside: planted.Group == "inside", Rules: []string{}}
		for i, mark := range marks {
			if mark.Kind != findingmatch.Matched || mark.Problem != planted.ID {
				continue
			}
			problem.Reported, problem.SameKind = true, problem.SameKind || mark.CategoryAgrees
			if !slices.Contains(problem.Rules, rules[i]) {
				problem.Rules = append(problem.Rules, rules[i])
			}
		}
		problems = append(problems, problem)
	}
	return problems, nil
}

func (s scanner) flagged(key evalmanifest.ReviewKey, located findingmatch.Located, report []byte) (Clean, error) {
	clean := Clean{Flags: []Flag{}, Excused: []Flag{}}
	findings, rules, marks, err := s.marks(key, located, report)
	if err != nil {
		return clean, err
	}
	for i, finding := range findings {
		flag := Flag{Rule: rules[i], Path: finding.File, Line: finding.Line, Message: finding.Sentence}
		if marks[i].Kind == findingmatch.PreExisting {
			clean.Excused = append(clean.Excused, flag)
		} else {
			clean.Flags = append(clean.Flags, flag)
		}
	}
	return clean, nil
}

// marks sorts the findings of a report. The rules come beside them, because a finding has only its category.
func (s scanner) marks(key evalmanifest.ReviewKey, located findingmatch.Located, report []byte) ([]findingmatch.Finding, []string, []findingmatch.Mark, error) {
	findings, err := findingmatch.ParseCoachSignals(s.rules, report)
	if err != nil {
		return nil, nil, nil, err
	}
	var parsed struct {
		Signals []struct {
			RuleID string `json:"rule_id"`
		} `json:"signals"`
	}
	if err := json.Unmarshal(report, &parsed); err != nil {
		return nil, nil, nil, err
	}
	if len(parsed.Signals) != len(findings) {
		return nil, nil, nil, fmt.Errorf("%d signals gave %d findings", len(parsed.Signals), len(findings))
	}
	rules := make([]string, len(findings))
	for i, signal := range parsed.Signals {
		rules[i] = signal.RuleID
	}
	return findings, rules, findingmatch.Match(s.rules, key, located, findings), nil
}
