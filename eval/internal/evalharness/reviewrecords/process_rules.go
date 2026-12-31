package reviewrecords

import (
	"errors"
	"fmt"
)

func checkProcess(process Process) []error {
	var problems []error
	if process.EndedAt.Before(process.StartedAt) {
		problems = append(problems, errors.New("ended_at is before started_at"))
	}
	fresh := process.Role == "request_1" || process.Role == "review"
	if fresh != (process.Continues == nil) {
		problems = append(problems, fmt.Errorf("continues: only request_1 and review start a fresh session, and this is %s", process.Role))
	}
	for i, usage := range process.Usage {
		if err := checkUsage(usage, fresh); err != nil {
			problems = append(problems, fmt.Errorf("usage[%d]%w", i, err))
		}
	}
	if first, called := firstMainCall(process.Calls); called && first != process.FirstRequest {
		problems = append(problems, errors.New("first_request differs from the first main call"))
	}
	return problems
}

func firstMainCall(calls []Call) (Tokens, bool) {
	for _, call := range calls {
		if call.Agent == "main" {
			return call.Tokens, true
		}
	}
	return Tokens{}, false
}

func checkUsage(usage ModelUsage, fresh bool) error {
	zero := Known[int64](0)
	if fresh && usage.Inherited != (Tokens{Input: zero, CacheWrite: zero, CacheWrite1h: zero, CacheRead: zero, Output: zero}) {
		return errors.New(".inherited must be zero in a fresh session")
	}
	if exceeds(usage.Cumulative.CacheWrite1h, usage.Cumulative.CacheWrite) {
		return errors.New(".cumulative.cache_write_1h is more than cache_write")
	}
	total, inherited := usage.Cumulative.kinds(), usage.Inherited.kinds()
	for i := range total {
		if exceeds(inherited[i], total[i]) {
			return errors.New(": cumulative is less than inherited")
		}
	}
	return nil
}

func (t Tokens) kinds() [5]Measured[int64] {
	return [5]Measured[int64]{t.Input, t.CacheWrite, t.CacheWrite1h, t.CacheRead, t.Output}
}

// exceeds is false when either side is unknown, because nothing is then known to be wrong.
func exceeds(a, b Measured[int64]) bool {
	left, leftKnown := a.Value()
	right, rightKnown := b.Value()
	return leftKnown && rightKnown && left > right
}
