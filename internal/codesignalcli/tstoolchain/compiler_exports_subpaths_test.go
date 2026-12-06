package tstoolchain

import "testing"

func TestEachLoadedSubpathAndEachConditionIsJudged(t *testing.T) {
	for _, exports := range []string{
		`{"./unstable/sync":"../x.js"}`,
		`{"./unstable/ast":"../x.js"}`,
		`{"./unstable/fs":"../x.js"}`,
		`{"./unstable/sync":{"node":"../x.js"}}`,
		`{"./unstable/sync":{"import":"../x.js"}}`,
		`{"./unstable/sync":{"default":"../x.js"}}`,
	} {
		if !manifestLeavesPackage(compilerWithExports(t, exports)) {
			t.Errorf("exportsLeavePackage(%s) = false, want true", exports)
		}
	}
}
