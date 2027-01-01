package reviewrun

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
)

// step is a node of a block: what it continues, and the agent processes it runs.
type step struct {
	parent    string
	processes []process
}

type process struct {
	role   string
	kind   Kind
	prompt string
}

var (
	study  = process{role: "review", kind: Plain, prompt: "blind-review"}
	author = "author"
	hooked = "author_with_hook"
)

// steps are the author sessions and the six arms (design, section 3). An act process keeps what its session has: the
// hook stays live after a session that had it, as it does for a user who installed it.
var steps = map[string]step{
	author:                  {processes: []process{{role: "author", kind: Plain, prompt: "author"}}},
	hooked:                  {processes: []process{{role: "author", kind: WithHook, prompt: "author"}}},
	"none":                  {parent: author},
	"coach_hook":            {parent: hooked},
	"blind":                 {parent: author, processes: []process{study, {role: "act", kind: Plain, prompt: "act"}}},
	"coach_hook_then_blind": {parent: hooked, processes: []process{study, {role: "act", kind: WithHook, prompt: "act"}}},
	"coach_tool":            {parent: author, processes: []process{{role: "review_and_act", kind: WithCoach, prompt: "coach-tool"}}},
	"coach_tool_then_blind": {parent: "coach_tool", processes: []process{study, {role: "act", kind: WithCoach, prompt: "act"}}},
}

// StepOrder is the order in which a block runs its arms and the sessions they continue. It is shuffled by the seed and
// the block, as far as a step can only follow the one it continues.
func StepOrder(arms []string, seed, block string) ([]string, error) {
	needed := map[string]bool{}
	for _, arm := range arms {
		if _, known := steps[arm]; !known || arm == author || arm == hooked {
			return nil, fmt.Errorf("%q is not an arm", arm)
		}
		for name := arm; name != ""; name = steps[name].parent {
			needed[name] = true
		}
	}
	var order []string
	random := seeded(seed, block)
	for len(order) < len(needed) {
		var ready []string
		for name := range needed {
			parent := steps[name].parent
			if !slices.Contains(order, name) && (parent == "" || slices.Contains(order, parent)) {
				ready = append(ready, name)
			}
		}
		slices.Sort(ready)
		order = append(order, ready[random.IntN(len(ready))])
	}
	return order, nil
}

// BlockOrder shuffles the blocks by the seed.
func BlockOrder(blocks []string, seed string) []string {
	order := slices.Clone(blocks)
	slices.Sort(order)
	seeded(seed, "blocks").Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	return order
}

// ModelRuns counts the agent processes that a block with these arms starts.
func ModelRuns(arms []string) (int, error) {
	order, err := StepOrder(arms, "", "")
	count := 0
	for _, name := range order {
		count += len(steps[name].processes)
	}
	return count, err
}

func seeded(seed, stream string) *rand.Rand {
	sum := sha256.Sum256([]byte(seed + "\x00" + stream))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(sum[:8]), binary.BigEndian.Uint64(sum[8:16])))
}
