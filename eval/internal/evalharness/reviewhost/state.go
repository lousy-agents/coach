package reviewhost

import (
	"slices"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

const (
	phasePilot        = "pilot"
	phaseConfirmatory = "confirmatory"
	phaseLabelling    = "labelling"

	outcomeFinished  = "finished"
	outcomeCompleted = "completed"
	outcomeLogin     = "login_refused"
	outcomeHarness   = "harness_error"
	mostAttempts     = 6
	outcomeStopped   = "stopped"
	statusUnfinished = "unfinished"
	statusFailed     = "failed"
)

// state is what the runner needs to go on after a crash. It is saved before and after every attempt at a block.
type state struct {
	RunID string `json:"run_id"`
	// Study is empty in a state from before there was a second study.
	Study  string `json:"study,omitempty"`
	Commit string `json:"commit"`
	Draft  string `json:"draft_sha256"`
	// Permission is the owner's decision that this run uses up.
	Permission Permission `json:"permission"`
	// Frozen is set once the confirmatory runs are released, and never changes afterwards.
	Frozen        *frozen                         `json:"frozen,omitempty"`
	Blocks        map[string]map[string][]attempt `json:"blocks"`
	ActiveSeconds float64                         `json:"active_seconds"`
	// LoginWorked is set by the first agent that got an answer. A refusal after that is an outage, not a wrong token.
	LoginWorked bool   `json:"login_worked"`
	PilotPushed string `json:"pilot_records_sha256_pushed,omitempty"`
	// PilotBudget decides the budget of the confirmatory runs, also after the runner started again.
	PilotBudget budgetUse `json:"pilot_budget"`
}

type frozen struct {
	SHA256 string `json:"sha256"`
	Commit string `json:"commit"`
}

// attempt is one try at a block. Without an outcome, the runner died during it, and its trials and tokens are then the
// most that it can have used.
type attempt struct {
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
	Outcome   string     `json:"outcome"`
	Step      string     `json:"step"`
	Trials    int        `json:"trials"`
	Tokens    int64      `json:"tokens"`
}

func (s *state) attempts(phase, block string) []attempt { return s.Blocks[phase][block] }

func (s *state) begin(phase, block string, at time.Time, trials int, tokens int64) int {
	if s.Blocks == nil {
		s.Blocks = map[string]map[string][]attempt{}
	}
	if s.Blocks[phase] == nil {
		s.Blocks[phase] = map[string][]attempt{}
	}
	s.Blocks[phase][block] = append(s.Blocks[phase][block], attempt{StartedAt: at, Trials: trials, Tokens: tokens})
	return len(s.Blocks[phase][block])
}

func blockStatus(attempts []attempt) string {
	broken := 0
	for _, try := range attempts {
		switch try.Outcome {
		case outcomeFinished:
			return outcomeFinished
		case outcomeStopped:
		default:
			broken++
		}
	}
	if broken >= mostAttempts {
		return statusFailed
	}
	return statusUnfinished
}

func (s *state) spent() (trials int, tokens int64) {
	for _, blocks := range s.Blocks {
		for _, attempts := range blocks {
			for _, try := range attempts {
				trials += try.Trials
				tokens += try.Tokens
			}
		}
	}
	return trials, tokens
}

// longest is the time the longest finished block of a phase took.
func (s *state) longest(phase string) time.Duration {
	longest := time.Duration(0)
	for _, attempts := range s.Blocks[phase] {
		for _, try := range attempts {
			if try.Outcome == outcomeFinished && try.EndedAt != nil {
				longest = max(longest, try.EndedAt.Sub(try.StartedAt))
			}
		}
	}
	return longest
}

// lastCall is the most that one call to the model is taken to use.
const lastCall = 250_000

// tokensOf counts what a record's processes used. A process that was cut off has no total. It counts with its calls so
// far, and one more as far as its cap allows.
func tokensOf(record reviewrecords.Record, mostPerProcess int64) int64 {
	total := int64(0)
	for _, process := range record.Processes {
		used, known := int64(0), len(process.Usage) > 0
		for _, model := range process.Usage {
			after, all := sum(model.SessionTotal)
			before, allBefore := sum(model.BeforeProcess)
			used += after - before
			known = known && all && allBefore
		}
		if !known {
			used = 0
			for _, call := range process.Calls {
				seen, _ := sum(call.Tokens)
				used += seen
			}
			used = max(used, min(used+lastCall, mostPerProcess))
		}
		total += used
	}
	return total
}

func sum(tokens reviewrecords.Tokens) (int64, bool) {
	total, known := int64(0), true
	for _, kind := range []reviewrecords.Measured[int64]{tokens.UncachedInput, tokens.CacheWrite, tokens.CacheRead, tokens.Output} {
		value, ok := kind.Value()
		total, known = total+value, known && ok
	}
	return total, known
}

func (s *state) count(phase string, blocks []string) (finished, failed int) {
	for _, block := range blocks {
		switch blockStatus(s.attempts(phase, block)) {
		case outcomeFinished:
			finished++
		case statusFailed:
			failed++
		}
	}
	return finished, failed
}

func (s *state) open(phase string, blocks []string) []string {
	return slices.DeleteFunc(slices.Clone(blocks), func(block string) bool {
		return blockStatus(s.attempts(phase, block)) != statusUnfinished
	})
}
