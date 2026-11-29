package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The #934 repro's first screen with --top 10. #934 expects the header to say
// whether project coverage is complete, before any finding, whether or not
// findings are present and whether or not --top withholds them. The file
// below yields a file-local finding, so --top 10 has one to print.
var _ = Describe("coach codesignal's first screen with --top when project coverage is incomplete (#934)", func() {
	It("states incomplete project coverage before the first finding, even when --top shows findings", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"go.mod":                   goModuleFile,
			".lousy-agents/coach.json": goLayerBypassPolicyConfigJSON,
			"pkg/handlers/handlers.go": handlerQueryingTheDatabaseDirectly,
			"pkg/service/types.go":     "package service\n\ntype Account struct{}\n",
			"pkg/service/reset.go":     "package service\n\ntype Config struct{ A, B, C int }\n\nfunc Reset(c *Config) {\n\tc.A = 1\n\tc.B = 2\n\tc.C = 3\n}\n",
		})

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, onlyGitOnPath(), "codesignal", "--baseline", "--top", "10")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		text := string(stdout)
		firstFinding := strings.Index(text, "rule_id:")
		Expect(firstFinding).To(BeNumerically(">=", 0), "--top 10 must print a finding for this row to mean anything: %s", text)
		statement := strings.Index(text, "project coverage: INCOMPLETE")
		Expect(statement).To(BeNumerically(">=", 0), "the first screen must say coverage is incomplete: %s", text)
		Expect(statement).To(BeNumerically("<", firstFinding), "the statement must come before the first finding: %s", text)
	})
})
