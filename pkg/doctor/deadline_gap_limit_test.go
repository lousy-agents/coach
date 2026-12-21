//go:build !race

package doctor_test

import "time"

// longestCheckGap is the most time a run may spend between two looks at its context: far below the hundreds of
// milliseconds an uncounted compile cost (review round 4, R4-M1; review round 5, R5-L3). CI runs these rows without
// the race detector in its distro-git job; deadline_gap_limit_race_test.go gives the limit under it.
const longestCheckGap = 100 * time.Millisecond
