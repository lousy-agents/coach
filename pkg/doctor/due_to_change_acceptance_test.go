package doctor_test

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const issuePage = "https://github.com/lousy-agents/coach/issues/"

// Doctor does not read every instruction file as the agents do yet. Each issue below changes a behavior, so until it is
// done no page may read as if that behavior were promised.
var _ = Describe("what the docs say of behavior that differs from the agents'", func() {
	read := func(page string) string {
		GinkgoHelper()
		body, err := os.ReadFile("../../docs/doctor/" + page)
		Expect(err).NotTo(HaveOccurred())
		return string(body)
	}

	DescribeTable("the policy lists it as due to change, with its issue", func(behavior, issue string) {
		_, section, found := strings.Cut(read("compatibility.md"), "\n## Due to change before the first release\n")
		Expect(found).To(BeTrue())
		section, _, _ = strings.Cut(section, "\n## ")

		Expect(section).To(MatchRegexp(`(?m)^\| ` + behavior + ` \|.*` + issuePage + issue + `\)`))
	},
		Entry(nil, "Imports that Claude Code skips although the file is there, .*", "1468"),
	)

	It("the package doc names each and leads to the policy", func() {
		pkg, _ := packageDoc()
		_, section, _ := strings.Cut(pkg.Doc, "\n# What will change before the first release\n")
		section, _, _ = strings.Cut(section, "\n# ")

		for _, behavior := range []string{"imports that Claude Code skips", "[compatibility policy]"} {
			Expect(section).To(ContainSubstring(behavior))
		}
	})
})
