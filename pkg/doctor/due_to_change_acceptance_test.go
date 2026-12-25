package doctor_test

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	dueToChange = "due to change before the first release"
	issuePage   = "https://github.com/lousy-agents/coach/issues/"
)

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
		Entry(nil, "Imports in list items and sentences", "1422"),
		Entry(nil, "Imports after four spaces or a tab", "1460"),
		Entry(nil, "Imports in HTML comments", "1460"),
		Entry(nil, "Imports in other HTML", "1460"),
		Entry(nil, "Imports with a `#section`", "1422"),
		Entry(nil, "Imports with a comma or full stop after them", "1422"),
		Entry(nil, "Imports of a file outside the repository", "1462"),
		Entry(nil, "An `AGENTS.md` with nothing else for Claude Code", "1462"),
		Entry(nil, "Files that git ignores", "1462"),
		Entry(nil, "An instruction file that is a link out of the repository", "1462"),
		Entry(nil, "`claudeMdExcludes`", "1462"),
		Entry(nil, "Imports past the fourth level", "1422"),
		Entry(nil, "Frontmatter", "1463"),
	)

	DescribeTable("the page about it says so too, with the issue", func(page, issue string) {
		found := false
		for _, paragraph := range strings.Split(read(page), "\n") {
			found = found || strings.Contains(paragraph, dueToChange) && strings.Contains(paragraph, issuePage+issue)
		}

		Expect(found).To(BeTrue())
	},
		Entry(nil, "rules/malformed-claude-import.md", "1422"),
		Entry(nil, "rules/malformed-claude-import.md", "1460"),
		Entry(nil, "rules/malformed-claude-import.md", "1462"),
		Entry(nil, "rules/external-claude-import.md", "1422"),
		Entry(nil, "rules/external-claude-import.md", "1462"),
		Entry(nil, "rules/too-deep-claude-import.md", "1422"),
		Entry(nil, "rules/unread-claude-import.md", "1422"),
		Entry(nil, "rules/missing-agents-md.md", "1462"),
		Entry(nil, "rules/missing-claude-md.md", "1462"),
		Entry(nil, "spec.md", "1422"),
		Entry(nil, "spec.md", "1460"),
		Entry(nil, "spec.md", "1462"),
		Entry(nil, "spec.md", "1463"),
	)

	It("the package doc names each and leads to the policy", func() {
		pkg, _ := packageDoc()
		_, section, _ := strings.Cut(pkg.Doc, "\n# What will change before the first release\n")
		section, _, _ = strings.Cut(section, "\n# ")

		for _, behavior := range []string{"list item", "comment", "other HTML", "four spaces", "#section", "comma", "AGENTS.md",
			".gitignore", "link to a place outside", "import of a file outside", "claudeMdExcludes", "four levels", "frontmatter",
			"[compatibility policy]"} {
			Expect(section).To(ContainSubstring(behavior))
		}
	})
})
