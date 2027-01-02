package recordedblocks

import (
	"math"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// mostUnlisted is how far the listed calls may be from the session's total before the split at the hook's first start
// is no longer a measurement.
const mostUnlisted = 0.02

type cost struct {
	milliseconds *float64
	tokens       *reviewanalysis.Tokens
}

// added is what a step added to the author's session. Of a session with the hook it is what came from the hook's
// first start on.
func added(record reviewrecords.Record) cost {
	if len(record.Processes) == 0 {
		return cost{}
	}
	last := record.Processes[len(record.Processes)-1]
	if record.Step == "author_with_hook" {
		started, ran := hookStarted(last)
		if !ran || started.After(last.EndedAt) {
			return cost{}
		}
		return cost{milliseconds: between(started, last.EndedAt), tokens: callsFrom(last, started)}
	}
	total := cost{milliseconds: between(record.Processes[0].StartedAt, last.EndedAt), tokens: &reviewanalysis.Tokens{}}
	for _, process := range record.Processes {
		total.tokens = total.tokens.Plus(usedBy(process))
	}
	return total
}

func between(from, to time.Time) *float64 {
	milliseconds := float64(to.Sub(from).Milliseconds())
	return &milliseconds
}

func hookRuns(process reviewrecords.Process) int {
	runs := 0
	for _, run := range process.CoachRuns {
		if run.Trigger == "hook" {
			runs++
		}
	}
	return runs
}

func hookStarted(process reviewrecords.Process) (time.Time, bool) {
	var first time.Time
	for _, run := range process.CoachRuns {
		if run.Trigger == "hook" && (first.IsZero() || run.StartedAt.Before(first)) {
			first = run.StartedAt
		}
	}
	return first, !first.IsZero()
}

// usedBy is the session's total less what it was when the process started.
func usedBy(process reviewrecords.Process) *reviewanalysis.Tokens {
	if len(process.Usage) == 0 {
		return nil
	}
	used := &reviewanalysis.Tokens{}
	for _, usage := range process.Usage {
		used = used.Plus(tokens(usage.SessionTotal)).Plus(tokens(usage.BeforeProcess).Times(-1))
	}
	return used
}

// callsFrom is what the process used less its calls before from. Tokens that no listed call has are thereby charged to
// what came after, which is against coach. It is never less than the calls after from.
func callsFrom(process reviewrecords.Process, from time.Time) *reviewanalysis.Tokens {
	earlier, later := &reviewanalysis.Tokens{}, &reviewanalysis.Tokens{}
	for _, call := range process.Calls {
		if call.At.Before(from) {
			earlier = earlier.Plus(tokens(call.Tokens))
		} else {
			later = later.Plus(tokens(call.Tokens))
		}
	}
	all, used := earlier.Plus(later), usedBy(process)
	if all == nil || used == nil || farFrom(*all.Uncached(), *used.Uncached()) || farFrom(all.CacheRead, used.CacheRead) {
		return nil
	}
	rest := used.Plus(earlier.Times(-1))
	return &reviewanalysis.Tokens{
		UncachedInput: max(rest.UncachedInput, later.UncachedInput), CacheWrite: max(rest.CacheWrite, later.CacheWrite),
		CacheWrite1h: max(rest.CacheWrite1h, later.CacheWrite1h), CacheRead: max(rest.CacheRead, later.CacheRead), Output: max(rest.Output, later.Output),
	}
}

func farFrom(listed, used float64) bool { return math.Abs(listed-used) > mostUnlisted*used }

func tokens(recorded reviewrecords.Tokens) *reviewanalysis.Tokens {
	input, inputKnown := recorded.UncachedInput.Value()
	written, writtenKnown := recorded.CacheWrite.Value()
	hour, hourKnown := recorded.CacheWrite1h.Value()
	read, readKnown := recorded.CacheRead.Value()
	output, outputKnown := recorded.Output.Value()
	if !inputKnown || !writtenKnown || !hourKnown || !readKnown || !outputKnown {
		return nil
	}
	return &reviewanalysis.Tokens{
		UncachedInput: float64(input), CacheWrite: float64(written), CacheWrite1h: float64(hour), CacheRead: float64(read), Output: float64(output),
	}
}
