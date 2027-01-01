package recordedblocks

import (
	"errors"
	"fmt"
	"slices"
)

// Tries is the runner's own list of every try at every block. Only it can tell a fault from a try that the runner
// stopped itself, because the open step's record looks the same.
type Tries struct {
	// SHA256 is the hash of the list itself.
	SHA256        string       `json:"-"`
	RecordsSHA256 string       `json:"records_sha256"`
	Blocks        []TriedBlock `json:"blocks"`
}

// TriedBlock has the tries in order: the first one is attempt 1.
type TriedBlock struct {
	BlockID  string `json:"block_id"`
	Attempts []Try  `json:"attempts"`
}

// Try has no outcome when the runner itself ended during it.
type Try struct {
	Outcome string `json:"outcome"`
	Step    string `json:"step"`
}

const (
	finishedTry = "finished"
	stoppedTry  = "stopped"
	runnerEnded = "runner_ended"
	// mostTries is a first try and the five restarts that the protocol allows.
	mostTries = 6
)

// outcomes are the runner's words for how a try ended. It leaves the word out when it was killed itself.
var outcomes = []string{finishedTry, stoppedTry, "harness_error", "usage_limit", "login_refused", ""}

func (t *Tries) check(rawSHA256 string) error {
	if t == nil {
		return errors.New("the runner's list of tries was not given")
	}
	if t.RecordsSHA256 != rawSHA256 {
		return errors.New("the list of tries is for other records")
	}
	for _, block := range t.Blocks {
		counted := 0
		for _, try := range block.Attempts {
			if !slices.Contains(outcomes, try.Outcome) {
				return fmt.Errorf("%s: a try ended with %q, which the runner does not know", block.BlockID, try.Outcome)
			}
			if try.Outcome != stoppedTry {
				counted++
			}
		}
		if counted > mostTries {
			return fmt.Errorf("%s: a block may not start again more than five times", block.BlockID)
		}
	}
	return nil
}

// unfinished gives the tries that did not finish, and takes their records away from attempts.
func (t *Tries) unfinished(attempts map[string]*attempt) ([]LeftOut, error) {
	var left []LeftOut
	known := map[string]bool{}
	for _, block := range t.Blocks {
		for i, try := range block.Attempts {
			key := attemptKey(block.BlockID, i+1)
			known[key] = true
			if try.Outcome == finishedTry {
				if attempts[key] == nil {
					attempts[key] = &attempt{block: block.BlockID, number: i + 1, steps: map[string]*recorded{}}
				}
				continue
			}
			delete(attempts, key)
			reason := try.Outcome
			if reason == "" {
				reason = runnerEnded
			}
			left = append(left, LeftOut{Block: block.BlockID, Attempt: i + 1, Step: try.Step, Reason: reason})
		}
	}
	for key := range attempts {
		if !known[key] {
			return nil, fmt.Errorf("%s: this try is not in the list of tries", key)
		}
	}
	return left, nil
}

func attemptKey(block string, number int) string { return fmt.Sprintf("%s.%d", block, number) }
