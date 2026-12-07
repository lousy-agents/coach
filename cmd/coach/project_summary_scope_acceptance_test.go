package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The summary line below the signals counts project findings alone. A diff that introduces only a file-level signal must
// not read as "introduced=0" under an unscoped label, beside a signal whose lifecycle is introduced (#1233).
var _ = Describe("The text report's project summary line names its scope (#1233)", func() {
	It("names the line as project findings only when a diff introduces a file-level signal and no project finding", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."],"layers":[{"name":"a","prefixes":["pkg/a"]}]}`+"\n")
		commitFile(repo, "pkg/a/a.go", "package a\n\nfunc F() int { return 1 }\n")
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "pkg/a/a.go", "package a\n\nfunc F(xs []int) int {\n\tn := 0\n\tfor _, x := range xs {\n\t\tif x > 0 {\n"+
			"\t\t\tfor i := 0; i < x; i++ {\n\t\t\t\tif i%2 == 0 {\n\t\t\t\t\tif i%3 == 0 {\n\t\t\t\t\t\tn++\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\treturn n\n}\n")

		stdout, stderr, _ := runCoachCodesignalRaw(repo, base, "--no-interactive")
		text := string(stdout)

		Expect(text).To(ContainSubstring("rule_id: complexity.max_nesting_depth"), "stderr: %s", stderr)
		Expect(text).To(ContainSubstring("lifecycle: introduced"))
		Expect(text).To(ContainSubstring("Project summary (project findings only): active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0\n"))
		for _, line := range strings.Split(text, "\n") {
			Expect(line).NotTo(HavePrefix("Project summary:"), "an unscoped summary line reads as a total of every signal")
		}
	})
})
