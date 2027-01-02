package modelstudy

import (
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// mostUnlisted is how far the listed calls may be from the session's total before a split at the hook's first start is
// no longer a measurement. The first study has the same limit.
const mostUnlisted = 0.02

var (
	errTokensUnknown = errors.New("the session did not report them")
	errCallsMissing  = errors.New("the listed calls differ too much from the session's total")
)

// spend adds the time, tokens and dollars of the session, up to the hook's first start if beforeHook is set.
func (m measurer) spend(state *State, record reviewrecords.Record, beforeHook bool) {
	if len(record.Processes) != 1 {
		state.Unmeasured = append(state.Unmeasured, "time and tokens: not one process")
		return
	}
	process := record.Processes[0]
	until := process.EndedAt
	started, ran := process.HookStarted()
	if beforeHook && ran {
		until = started
	}
	seconds := until.Sub(process.StartedAt).Seconds()
	state.Seconds = &seconds
	used, err := usedByModel(process)
	if err == nil && beforeHook && ran {
		used, err = usedBefore(process, used, started)
	}
	if err != nil {
		state.Unmeasured = append(state.Unmeasured, "tokens: "+err.Error())
		return
	}
	total, dollars := &reviewanalysis.Tokens{}, 0.0
	for model, tokens := range used {
		total = total.Plus(&tokens)
		price, listed := m.plan.Prices[model]
		if !listed {
			state.Unmeasured = append(state.Unmeasured, "dollars: the plan has no price for "+model)
			state.Tokens = nil
			return
		}
		dollars += price.of(tokens)
	}
	state.Tokens, state.Dollars = total, &dollars
}
