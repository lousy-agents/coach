package main

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The next-step line for a TypeScript repository with no project policy (no_policy_typescript_hint_acceptance_test.go)
// counts a tracked .mts or .cts source as TypeScript, as the scan does (#1065, Task B), and a declaration file of any of the
// three extensions as none, because it declares types and the scan reads nothing in it. A source under node_modules or a
// dot-prefixed directory counts as none either, because tsc skips it and the scan never counts it as first-party.
var _ = Describe("The no-policy hint for a repository whose only TypeScript is a .mts or .cts file", func() {
	hintFor := func(tracked string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, tracked, "export const A = 1;\n")
		var env []string
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, "CI=") {
				env = append(env, entry)
			}
		}
		_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, env, "", "codesignal", "--baseline")
		return string(stderr)
	}

	DescribeTable("prints the line",
		func(tracked string) {
			Expect(hintFor(tracked)).To(ContainSubstring(noPolicyTypeScriptHint))
		},
		Entry("for a .mts source", "src/a.mts"),
		Entry("for a .cts source", "src/a.cts"),
		Entry("for a .ts source, the control that passes before the change", "src/a.ts"),
		Entry("for a .ts source under vendor, which tsc does not skip, as the scan counts it", "vendor/a.ts"),
	)

	DescribeTable("prints no line",
		func(tracked string) {
			Expect(hintFor(tracked)).NotTo(ContainSubstring("no project policy was found"))
		},
		Entry("for a .d.mts declaration file alone", "src/types.d.mts"),
		Entry("for a .d.cts declaration file alone", "src/types.d.cts"),
		Entry("for a .d.ts declaration file alone, as for the other two", "src/types.d.ts"),
		Entry("for a .mjs file, which is JavaScript", "src/a.mjs"),
		Entry("for a .ts source under node_modules, which tsc skips and the scan does not count", "node_modules/pkg/index.ts"),
		Entry("for a .ts source under a dot-prefixed directory, which tsc skips and the scan does not count", ".cache/a.ts"),
	)
})
