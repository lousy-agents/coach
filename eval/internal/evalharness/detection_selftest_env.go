package evalharness

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
)

// overrideVariable is the environment variable a coach built with -tags coach_eval_override reads.
const overrideVariable = "COACH_EVAL_OVERRIDE"

// withOverride runs fn with COACH_EVAL_OVERRIDE set to value, or unset when value is empty, and puts the caller's own
// value back after: a caller's override must neither leak into the baseline nor survive a mutation.
func withOverride(value string, fn func()) {
	previous, had := os.LookupEnv(overrideVariable)
	defer func() {
		if had {
			os.Setenv(overrideVariable, previous)
			return
		}
		os.Unsetenv(overrideVariable)
	}()
	if value == "" {
		os.Unsetenv(overrideVariable)
	} else {
		os.Setenv(overrideVariable, value)
	}
	fn()
}

// detectUnder is the detection command run with the override and the arguments given: its exit code, the table it
// printed and what it said on its error output.
func detectUnder(override string, args []string) (code int, table detectionTable, stderr string) {
	var out, errOut bytes.Buffer
	withOverride(override, func() { code = Detection(args, &out, &errOut) })
	if out.Len() > 0 {
		_ = json.Unmarshal(out.Bytes(), &table)
	}
	return code, table, strings.TrimSpace(errOut.String())
}
