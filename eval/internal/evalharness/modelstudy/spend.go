package modelstudy

import (
	"errors"
	"math"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// mostUnlisted is how far the listed calls may be from the session's total before a split at the hook's first start is
// no longer a measurement. The first study has the same limit.
const mostUnlisted = 0.02

var (
	errTokensUnknown = errors.New("the session did not report them")
	errCallsMissing  = errors.New("the listed calls differ too much from the session's total")
)

type byModel map[string]reviewanalysis.Tokens

func (b byModel) add(model string, recorded reviewrecords.Tokens, factor float64) error {
	tokens := recordedblocks.Tokens(recorded)
	if tokens == nil {
		return errTokensUnknown
	}
	before := b[model]
	b[model] = *before.Plus(tokens.Times(factor))
	return nil
}

// usedByModel is the session's total less what it was when the process started.
func usedByModel(process reviewrecords.Process) (byModel, error) {
	used := byModel{}
	for _, usage := range process.Usage {
		if err := errors.Join(used.add(usage.Model, usage.SessionTotal, 1), used.add(usage.Model, usage.BeforeProcess, -1)); err != nil {
			return nil, err
		}
	}
	if len(used) == 0 {
		return nil, errTokensUnknown
	}
	return used, nil
}

// usedBefore is what the calls before the given time used. Tokens that no listed call has are not in it, so they are
// charged to what came after the hook.
func usedBefore(process reviewrecords.Process, used byModel, until time.Time) (byModel, error) {
	earlier, listed := byModel{}, byModel{}
	for _, call := range process.Calls {
		if err := listed.add(call.Model, call.Tokens, 1); err != nil {
			return nil, err
		}
		if call.At.Before(until) {
			if err := earlier.add(call.Model, call.Tokens, 1); err != nil {
				return nil, err
			}
		}
	}
	all, total := listed.sum(), used.sum()
	if farFrom(*all.Uncached(), *total.Uncached()) || farFrom(all.CacheRead, total.CacheRead) {
		return nil, errCallsMissing
	}
	return earlier, nil
}

func (b byModel) sum() *reviewanalysis.Tokens {
	total := &reviewanalysis.Tokens{}
	for _, tokens := range b {
		total = total.Plus(&tokens)
	}
	return total
}

func farFrom(listed, used float64) bool { return math.Abs(listed-used) > mostUnlisted*used }
