package reviewrecords

import (
	"errors"
	"fmt"
	"slices"
)

func checkProcess(process Process) []error {
	var problems []error
	if err := checkTimes(process.StartedAt, process.EndedAt); err != nil {
		problems = append(problems, err)
	}
	fresh := process.Role == "author" || process.Role == "review"
	if fresh != (process.PromptCacheGapMS == nil) {
		problems = append(problems, fmt.Errorf("prompt_cache_gap_ms: only author and review start a fresh session and have none, and this is %s", process.Role))
	}
	var models []string
	for i, usage := range process.Usage {
		if slices.Contains(models, usage.Model) {
			problems = append(problems, fmt.Errorf("usage[%d] counts model %s twice", i, usage.Model))
		}
		models = append(models, usage.Model)
		if err := checkUsage(usage, fresh); err != nil {
			problems = append(problems, fmt.Errorf("usage[%d]%w", i, err))
		}
	}
	return problems
}

func checkUsage(usage ModelUsage, fresh bool) error {
	zero := Known[int64](0)
	if fresh && usage.BeforeProcess != (Tokens{UncachedInput: zero, CacheWrite: zero, CacheWrite1h: zero, CacheRead: zero, Output: zero}) {
		return errors.New(".before_process must be zero in a fresh session")
	}
	if exceeds(usage.SessionTotal.CacheWrite1h, usage.SessionTotal.CacheWrite) {
		return errors.New(".session_total.cache_write_1h is more than cache_write")
	}
	total, before := usage.SessionTotal.kinds(), usage.BeforeProcess.kinds()
	for i := range total {
		if exceeds(before[i], total[i]) {
			return errors.New(": session_total is less than before_process")
		}
	}
	return nil
}

func (t Tokens) kinds() [5]Measured[int64] {
	return [5]Measured[int64]{t.UncachedInput, t.CacheWrite, t.CacheWrite1h, t.CacheRead, t.Output}
}

// exceeds is false when either side is unknown, because nothing is then known to be wrong.
func exceeds(a, b Measured[int64]) bool {
	left, leftKnown := a.Value()
	right, rightKnown := b.Value()
	return leftKnown && rightKnown && left > right
}
