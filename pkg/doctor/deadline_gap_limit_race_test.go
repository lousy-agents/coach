//go:build race

package doctor_test

import "time"

// longestCheckGap under the race detector, which CI's verify job runs: GC marking alone can take about 170 ms there
// on a shared runner, inside a run that looks at its context every few milliseconds, so the race build allows that
// while still failing a span the run does not count (#1409). Without the race detector the limit is 100 ms.
const longestCheckGap = 250 * time.Millisecond
