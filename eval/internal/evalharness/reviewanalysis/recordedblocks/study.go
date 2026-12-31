package recordedblocks

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// Plan is what the protocol fixes about the records to read.
type Plan struct {
	Phase          string
	Arms           []string
	ProtocolSHA256 string
	Posted         *Posted
}

// Study is every finished block, and every one that is not, with the reason.
type Study struct {
	Blocks        []reviewanalysis.Block
	Left          []LeftOut
	HeldBack      []string
	Records       int
	Versions      reviewrecords.Versions
	RecordsSHA256 string
}

// LeftOut is one attempt at a block that does not count.
type LeftOut struct {
	Block   string `json:"block"`
	Attempt int    `json:"attempt"`
	Step    string `json:"step"`
	Reason  string `json:"reason"`
}

// arms says which steps an arm needs, in order. What a session cost comes from all of them but author, which ends
// before any review.
var arms = map[string][]string{
	"none":                  {"author"},
	"blind":                 {"blind"},
	"coach_hook":            {"author_with_hook"},
	"coach_hook_then_blind": {"author_with_hook", "coach_hook_then_blind"},
	"coach_tool":            {"coach_tool"},
	"coach_tool_then_blind": {"coach_tool", "coach_tool_then_blind"},
}

// faults are the ways a step ends that say nothing about a method, so that the block is run again.
var faults = []string{"harness_error", "usage_limit"}

type attempt struct {
	block  string
	number int
	steps  map[string]*recorded
}

// Load reads the records in dir. It fails rather than leave anything out silently.
func Load(dir string, plan Plan) (Study, error) {
	read, err := readFiles(dir)
	if err != nil {
		return Study{}, err
	}
	if err := plan.checkProtocol(read.records); err != nil {
		return Study{}, err
	}
	study := Study{HeldBack: read.held, RecordsSHA256: read.sha256}
	attempts := map[string]*attempt{}
	for _, name := range slices.Sorted(maps.Keys(read.records)) {
		record := read.records[name]
		if record.Phase != plan.Phase {
			continue
		}
		if study.Records > 0 && !sameVersions(study.Versions, record.Versions) {
			return Study{}, fmt.Errorf("%s: a pinned version changed during the run", record.Name())
		}
		study.Records++
		study.Versions = record.Versions
		key := fmt.Sprintf("%s.%d", record.BlockID, record.Attempt)
		if attempts[key] == nil {
			attempts[key] = &attempt{block: record.BlockID, number: record.Attempt, steps: map[string]*recorded{}}
		}
		attempts[key].steps[record.Step] = record
	}
	needed, err := stepsOf(plan.Arms)
	if err != nil {
		return Study{}, err
	}
	for _, each := range sorted(attempts) {
		if left := each.unusable(needed, read.held); left != nil {
			study.Left = append(study.Left, *left)
			continue
		}
		block, err := each.asBlock(plan.Arms, needed)
		if err != nil {
			return Study{}, err
		}
		study.Blocks = append(study.Blocks, block)
	}
	return study, nil
}

func sorted(attempts map[string]*attempt) []*attempt {
	all := make([]*attempt, 0, len(attempts))
	for _, each := range attempts {
		all = append(all, each)
	}
	slices.SortFunc(all, func(a, b *attempt) int {
		return cmp.Or(cmp.Compare(a.block, b.block), cmp.Compare(a.number, b.number))
	})
	return all
}

func stepsOf(names []string) ([]string, error) {
	var steps []string
	for _, arm := range names {
		if arms[arm] == nil {
			return nil, fmt.Errorf("the protocol has an unknown arm %q", arm)
		}
		for _, step := range arms[arm] {
			if !slices.Contains(steps, step) {
				steps = append(steps, step)
			}
		}
	}
	return steps, nil
}

// unusable looks for a fault before it looks for a missing step, because a fault is why later steps are missing.
func (a *attempt) unusable(needed, held []string) *LeftOut {
	left := func(step, reason string) *LeftOut {
		return &LeftOut{Block: a.block, Attempt: a.number, Step: step, Reason: reason}
	}
	for _, step := range needed {
		if record := a.steps[step]; record != nil && slices.Contains(faults, record.Exit.Reason) {
			return left(step, record.Exit.Reason)
		}
	}
	for _, step := range needed {
		record := a.steps[step]
		switch {
		case record == nil && a.wasHeldBack(step, held):
			return left(step, "held_back")
		case record == nil:
			return left(step, "no_record")
		case !ranHookAsExpected(record.Processes):
			return left(step, "hook_runs")
		}
	}
	return nil
}

// wasHeldBack goes by the file name, because a held record is not here to be read. The reviewer is in the name of
// the steps that have one.
func (a *attempt) wasHeldBack(step string, held []string) bool {
	return slices.ContainsFunc(held, func(name string) bool {
		return strings.HasPrefix(name, a.block+"."+step+".") && strings.HasSuffix(name, fmt.Sprintf(".%d", a.number))
	})
}

func (a *attempt) asBlock(names, needed []string) (reviewanalysis.Block, error) {
	for _, step := range needed {
		if a.steps[step].grades == nil {
			return reviewanalysis.Block{}, fmt.Errorf("%s: this record has no grades", a.steps[step].Name())
		}
	}
	task := a.steps[needed[0]].Task
	block := reviewanalysis.Block{Task: task.ID, Language: task.Language, Origin: task.Origin, Arms: map[string]reviewanalysis.Result{}}
	for _, arm := range names {
		block.Arms[arm] = a.result(arm)
	}
	return block, nil
}

// sameVersions compares what both languages share. The image differs between them.
func sameVersions(a, b reviewrecords.Versions) bool {
	return a.Coach == b.Coach && a.Solver == b.Solver && a.HookScriptSHA256 == b.HookScriptSHA256 && a.TypeScript == b.TypeScript
}
