package evalharness

import (
	"fmt"
	"strings"
)

// absentProbeOverride is no override a coach with the override could read: it names a rule that does not exist.
const absentProbeOverride = `{"disable":["no.such.rule"]}`

// probeOverride asks the coach to read an override it must refuse. A coach built with -tags coach_eval_override reads
// it while it initialises, so even --version exits 2 and names the variable; a build without the tag never looks at it.
// An override that was accepted would turn every mutation into a scan with no mutation in it, so that H3 stayed green
// for a reason that proves nothing.
func probeOverride(coach string) error {
	var stderr string
	var err error
	withOverride(absentProbeOverride, func() { _, stderr, err = runSplit(".", coach, "--version") })
	if status := antipatternExit(err); status == detectionUnusableStatus && strings.Contains(stderr, overrideVariable) {
		return nil
	}
	return fmt.Errorf("the override is absent: %s did not refuse an invalid %s, so it was not built with -tags coach_eval_override", coach, overrideVariable)
}

const detectionUnusableStatus = 2
