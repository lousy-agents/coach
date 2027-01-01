package installtests

import (
	"encoding/json"
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func caseNames(suite string) []string {
	GinkgoHelper()
	output := evaluate(`
		import { suites } from "./cases.mjs";
		const tools = Object.fromEntries(suites["` + suite + `"].tools.map((name) => [name, name]));
		console.log(suites["` + suite + `"].cases(tools).map(({ name }) => name).join("\n"));`)
	return strings.Split(strings.TrimSpace(output), "\n")
}

var _ = Describe("the npm releases that the install tests use", func() {
	It("do not include npm 10 in the lock file", func() {
		content, err := os.ReadFile("tools/package-lock.json")
		Expect(err).NotTo(HaveOccurred())
		var lock struct {
			Packages map[string]json.RawMessage `json:"packages"`
		}
		Expect(json.Unmarshal(content, &lock)).To(Succeed())

		Expect(lock.Packages).To(HaveKey("node_modules/npm11"))
		Expect(lock.Packages).To(HaveKey("node_modules/npm12"))
		Expect(lock.Packages).NotTo(HaveKey("node_modules/npm10"))
	})

	DescribeTable("are npm 11 and npm 12 alone",
		func(suite string) {
			names := caseNames(suite)

			Expect(names).To(ContainElement("npm 11: global install"))
			Expect(names).To(ContainElement("npm 12: global install"))
			Expect(names).NotTo(ContainElement(HavePrefix("npm 10:")))
		},
		Entry("in the full suite", "full"),
		Entry("in the portable suite", "portable"),
		Entry("in the Alpine suite", "alpine"),
	)

	It("include a run of coach on the lowest Node that the package promises", func() {
		Expect(caseNames("full")).To(ContainElement("npm 11: coach on Node 24.0.0"))
		script, err := os.ReadFile("run.sh")
		Expect(err).NotTo(HaveOccurred())
		Expect(string(script)).To(ContainSubstring(`lowest_node="node@24.0.0"`))
	})
})
