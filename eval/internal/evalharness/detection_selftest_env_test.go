package evalharness

import (
	"os"
	"testing"
)

// The caller's own COACH_EVAL_OVERRIDE is theirs: no run of the selftest sets one that outlives it, and none removes one
// they had. (#785: pinned by no row through the command, which exits as soon as it returns)
func TestWithOverrideRestoresACallersOwnValue(t *testing.T) {
	t.Setenv(overrideVariable, `{"disable":["caller"]}`)

	var during string
	withOverride(`{"disable":["selftest"]}`, func() { during = os.Getenv(overrideVariable) })

	if during != `{"disable":["selftest"]}` {
		t.Errorf("during the run the variable = %q, want the override of the run", during)
	}
	if after := os.Getenv(overrideVariable); after != `{"disable":["caller"]}` {
		t.Errorf("after the run the variable = %q, want the caller's own value back", after)
	}
}

func TestWithOverrideLeavesNothingBehindWhenTheCallerHadNone(t *testing.T) {
	t.Setenv(overrideVariable, "")
	_ = os.Unsetenv(overrideVariable)

	withOverride(`{"disable":["selftest"]}`, func() {})

	if value, set := os.LookupEnv(overrideVariable); set {
		t.Errorf("after the run the variable is set to %q, want it unset as the caller had it", value)
	}
}

func TestWithOverrideRunsWithNoOverrideWhenGivenNone(t *testing.T) {
	t.Setenv(overrideVariable, `{"disable":["caller"]}`)

	var set bool
	withOverride("", func() { _, set = os.LookupEnv(overrideVariable) })

	if set {
		t.Error("a baseline run must not see the caller's override")
	}
	if after := os.Getenv(overrideVariable); after != `{"disable":["caller"]}` {
		t.Errorf("after the run the variable = %q, want the caller's own value back", after)
	}
}
