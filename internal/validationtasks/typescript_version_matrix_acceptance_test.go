package validationtasks

import (
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

var _ = Describe("every supported TypeScript version is installed on its own lockfile and tested in CI (TSV-10)", func() {
	installed := func(path string) string {
		GinkgoHelper()
		var lock struct {
			Packages map[string]struct {
				Version   string `json:"version"`
				Integrity string `json:"integrity"`
			} `json:"packages"`
		}
		Expect(json.Unmarshal([]byte(readRepoText(path)), &lock)).To(Succeed())
		compiler := lock.Packages["node_modules/typescript"]
		Expect(compiler.Integrity).NotTo(BeEmpty(), path)
		return compiler.Version
	}

	It("installs exactly the supported set", func() {
		Expect([]string{installed("js/semantics/package-lock.json"), installed("js/semantics/compilers/ts-7.1/package-lock.json")}).
			To(Equal(tstoolchain.SupportedTypescriptVersions))
	})

	DescribeTable("each CI job that runs a sidecar or backend suite runs it on every supported version",
		func(job string) {
			body := jobBody(readRepoText(".github/workflows/ci.yml"), job)

			Expect(body).To(ContainSubstring(`typescript: ["`+strings.Join(tstoolchain.SupportedTypescriptVersions, `", "`)+`"]`), job)
			Expect(body).To(ContainSubstring("COACH_TEST_TYPESCRIPT: ${{ matrix.typescript }}"), job)
			Expect(body).To(ContainSubstring("mise run js-test"), "the sidecar suite runs on this Node major too")
			Expect(needsList(jobBody(readRepoText(".github/workflows/ci.yml"), "status"))).To(ContainElement(job))
		},
		Entry("the backend and sidecar suites on Node 24", "ts-project-backend"),
		Entry("the backend and sidecar suites on Node 26", "ts-project-backend-node26"),
	)
})
