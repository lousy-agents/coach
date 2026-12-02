package main

import (
	. "github.com/onsi/gomega"
)

// expectTestFileRowOutcome is what the test-file row of each scaffold spec asserts (#1111, #1132 AC9): a layer-violating
// import written in app/domain/model.test.ts is no finding at the default scope and one finding, anchored on that file and
// stamped test_only, under --scope all, with project coverage complete either way.
func expectTestFileRowOutcome(stdout, stderr []byte, exitCode int, scope []string) {
	changes := projectChangesOf(stdout, layerViolationRule)
	if len(scope) == 0 {
		ExpectWithOffset(1, changes).To(BeEmpty(), "%.600s stderr: %s", stdout, stderr)
	} else {
		ExpectWithOffset(1, projectChangePaths(changes)).To(ConsistOf("app/domain/model.test.ts"), "%.600s stderr: %s", stdout, stderr)
		ExpectWithOffset(1, sourceScopeForPath(stdout, "app/domain/model.test.ts")).To(Equal("test_only"))
	}
	ExpectWithOffset(1, decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "the test file is in the tsconfig, so it is no gap at either scope")
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
}

func testFileRowScanArgs(scope []string) []string {
	return append([]string{"--baseline", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, scope...)
}
