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

// Plan is what the protocol fixes about the records to read. Tasks holds the hash of each task by language and ID.
// RawPosted is the comment that stated the hash of the raw records when the last run had ended.
type Plan struct {
	Phase          string
	Arms           []string
	Tasks          map[string]map[string]string
	Pins           Pins
	ProtocolSHA256 string
	Posted         *Posted
	RawPosted      *Posted
}

// Study is every finished block, and everything that did not become one.
type Study struct {
	Blocks        []reviewanalysis.Block
	Left          []LeftOut
	Unfinished    []string
	Flagged       []Flagged
	HeldBack      []string
	Regraded      []string
	Records       int
	RecordsSHA256 string
	RawSHA256     string
	Versions      reviewrecords.Versions
}

// Flagged is a record whose grading found a sign of tampering. It still counts.
type Flagged struct {
	Record string   `json:"record"`
	Flags  []string `json:"flags"`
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

// mostAttempts is a first try and the five restarts that the protocol allows. A try without a recorded fault is one
// that the runner stopped itself, and does not count.
const mostAttempts = 6

type attempt struct {
	block  string
	number int
	steps  map[string]*recorded
}

// Load reads the records in dir. It fails rather than leave anything out silently.
func Load(dir string, plan Plan) (Study, error) {
	if err := plan.check(); err != nil {
		return Study{}, err
	}
	needed, err := stepsOf(plan.Arms)
	if err != nil {
		return Study{}, err
	}
	read, err := readFiles(dir)
	if err != nil {
		return Study{}, err
	}
	if err := read.attach(); err != nil {
		return Study{}, err
	}
	if err := plan.checkRaw(read); err != nil {
		return Study{}, err
	}
	study := Study{HeldBack: read.held, Regraded: read.regraded, RecordsSHA256: read.sha256, RawSHA256: read.rawSHA256}
	attempts, err := study.group(read.records, plan)
	if err != nil {
		return Study{}, err
	}
	if block := triedTooOften(attempts, needed, read.held); block != "" {
		return Study{}, fmt.Errorf("%s: a block may not start again more than five times", block)
	}
	finished := map[string]bool{}
	for _, each := range attempts {
		if left := each.unusable(needed, read.held); left != nil {
			study.Left = append(study.Left, *left)
			continue
		}
		block, err := each.asBlock(plan.Arms, needed)
		if err != nil {
			return Study{}, err
		}
		if finished[block.Task] {
			return Study{}, fmt.Errorf("%s: this task was finished twice", block.Task)
		}
		finished[block.Task] = true
		study.Blocks = append(study.Blocks, block)
	}
	for _, language := range slices.Sorted(maps.Keys(plan.Tasks)) {
		for _, task := range slices.Sorted(maps.Keys(plan.Tasks[language])) {
			if !finished[task] && plan.Phase == confirmatory {
				study.Unfinished = append(study.Unfinished, task)
			}
		}
	}
	return study, nil
}

// group checks every record of the phase and sorts it to its attempt.
func (s *Study) group(records map[string]*recorded, plan Plan) ([]*attempt, error) {
	attempts := map[string]*attempt{}
	for _, name := range slices.Sorted(maps.Keys(records)) {
		record := records[name]
		if record.Phase != plan.Phase {
			continue
		}
		if err := plan.checkRecord(record); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		s.Records++
		s.Versions = record.Versions
		if record.grades != nil && len(record.grades.IntegrityFlags) > 0 {
			s.Flagged = append(s.Flagged, Flagged{Record: name, Flags: record.grades.IntegrityFlags})
		}
		key := fmt.Sprintf("%s.%d", record.BlockID, record.Attempt)
		if attempts[key] == nil {
			attempts[key] = &attempt{block: record.BlockID, number: record.Attempt, steps: map[string]*recorded{}}
		}
		if attempts[key].steps[record.Step] != nil {
			return nil, fmt.Errorf("%s: this step of the block is recorded twice, by another reviewer or as a repeat", name)
		}
		attempts[key].steps[record.Step] = record
	}
	if s.Records == 0 {
		return nil, fmt.Errorf("the directory has no %s records", plan.Phase)
	}
	return sorted(attempts), nil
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

func triedTooOften(attempts []*attempt, needed, held []string) string {
	tries := map[string]int{}
	for _, each := range attempts {
		if left := each.unusable(needed, held); left == nil || slices.Contains(faults, left.Reason) {
			tries[each.block]++
		}
		if tries[each.block] > mostAttempts {
			return each.block
		}
	}
	return ""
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
		case hookRanUnexpectedly(record.Processes):
			return left(step, "unexpected_hook")
		case record.grades == nil && a.gradesWereHeldBack(record, held):
			return left(step, "grades_held_back")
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

func (*attempt) gradesWereHeldBack(record *recorded, held []string) bool {
	return slices.ContainsFunc(held, func(name string) bool { return strings.HasPrefix(name, record.Name()+".grades.") })
}

func (a *attempt) asBlock(names, needed []string) (reviewanalysis.Block, error) {
	for _, step := range needed {
		if a.steps[step].grades == nil {
			return reviewanalysis.Block{}, fmt.Errorf("%s: this record has no grades", a.steps[step].Name())
		}
	}
	first := a.steps[needed[0]]
	task := first.Task
	for _, step := range needed {
		if a.steps[step].Task != task {
			return reviewanalysis.Block{}, fmt.Errorf("%s: this step is of another task than its block", a.steps[step].Name())
		}
		if !samePlanted(a.steps[step].grades.Problems, first.grades.Problems) {
			return reviewanalysis.Block{}, fmt.Errorf("%s: this step was graded for other problems than its block", a.steps[step].Name())
		}
	}
	block := reviewanalysis.Block{Task: task.ID, Language: task.Language, Origin: task.Origin, Arms: map[string]reviewanalysis.Result{}}
	for _, arm := range names {
		block.Arms[arm] = a.result(arm)
	}
	return block, nil
}

// samePlanted compares what was planted, in any order, and not what became of it.
func samePlanted(a, b []reviewrecords.Problem) bool {
	byID := func(x, y reviewrecords.Problem) int { return cmp.Compare(x.ID, y.ID) }
	return slices.EqualFunc(slices.SortedFunc(slices.Values(a), byID), slices.SortedFunc(slices.Values(b), byID), func(x, y reviewrecords.Problem) bool {
		return x.ID == y.ID && x.Class == y.Class && x.CoachRules == y.CoachRules
	})
}
