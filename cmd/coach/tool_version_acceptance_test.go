package main

import (
	"bytes"
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal tool version", func() {
	When("the binary was built without a release version", func() {
		It("records dev in scope.tool_version of the JSON report", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			var raw struct {
				Scope map[string]json.RawMessage `json:"scope"`
			}
			Expect(json.Unmarshal(stdout, &raw)).To(Succeed(), "stdout: %s", stdout)
			Expect(raw.Scope).To(HaveKeyWithValue("tool_version", json.RawMessage(`"dev"`)))
		})

		It("prints a coach <version> header line among the first lines of the text report", func() {
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			lines := strings.Split(string(stdout), "\n")
			Expect(lines[:min(3, len(lines))]).To(ContainElement("coach dev"))
		})
	})
})

// belowVersionHeader drops the leading "coach <version>" line so specs that pin the report's own opening lines
// do not each restate it.
func belowVersionHeader(stdout []byte) []byte {
	_, rest, found := bytes.Cut(stdout, []byte("\n"))
	Expect(found).To(BeTrue(), "stdout: %s", stdout)
	return rest
}
