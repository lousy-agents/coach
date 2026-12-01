package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TypeScript's module-specific extensions, .mts and .cts, are TypeScript sources (#1065, Task B). The file-local rules
// read them as they read a .ts file, whichever way coach is asked to scan: the extension decides the language, nothing
// else does.
var _ = Describe("A .mts or .cts file is read by the per-file rules as TypeScript", func() {
	DescribeTable("state.hidden_input_mutation reports the same finding as for a .ts file",
		func(path string) {
			signals := baselineHiddenInputSignals(path, tsOneFunctionTwoWrites)

			Expect(signals).To(HaveLen(1), "the same source in %s as in reset.ts", path)
			Expect(siteRows(signals[0])).To(Equal([]uint{1, 2}))
		},
		Entry("a .mts file", "reset.mts"),
		Entry("a .cts file", "reset.cts"),
		Entry("a .ts file, the control that passes before the change", "reset.ts"),
	)

	DescribeTable("a diff scan reads a changed file the same way",
		func(path string) {
			repo := newTempGitRepo()
			baseSHA := commitFile(repo, path, "export function reset(row: Row) {\n  row.seen = true;\n}\n")
			commitFile(repo, path, tsOneFunctionTwoWrites)

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, baseSHA, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			Expect(hiddenInputSignals(decodeCoachReport(stdout), path)).To(HaveLen(1), "stdout: %.400s", stdout)
		},
		Entry("a .mts file", "reset.mts"),
		Entry("a .cts file", "reset.cts"),
	)
})
