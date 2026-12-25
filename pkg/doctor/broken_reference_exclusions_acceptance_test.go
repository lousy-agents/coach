package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: what is not reported (AC-10.2)", func() {
	DescribeTable("a target that is not a relative path in the tree",
		func(target string) {
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree("[a]("+target+")\n", nil)}))
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree("---\nsee: \""+target+"\"\n---\n", nil)}))
		},
		Entry("a web address", "https://example.com/gone.md"),
		Entry("a mail address", "mailto:team@example.com"),
		Entry("an upper-case scheme", "HTTPS://example.com/gone.md"),
		Entry("a scheme with + - .", "vscode+x-y.z:gone.md"),
		Entry("a Windows drive path, which reads as a scheme on every OS", "C:/docs/gone.md"),
		Entry("a Windows drive path with backslashes, which only its scheme leaves out", `C:\docs\gone.md`),
		Entry("a fragment", "#setup"),
		Entry("a query", "?tab=readme"),
		Entry("an absolute path", "/docs/gone.md"),
		Entry("a scheme-relative address", "//example.com/gone.md"),
		Entry("a home path", "~/gone.md"),
		Entry("the home folder", "~"),
		Entry("a path that leaves the tree, which only a parent folder could answer", "../gone.md"),
	)

	DescribeTable("a target too long to be a path is still read for where it leads",
		func(start string) {
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree("[a]("+start+strings.Repeat("a", 5000)+")\n", nil)}))
		},
		Entry("absolute", "/"),
		Entry("home", "~/"),
		Entry("above the root", "../"),
		Entry("above the root after a folder", "docs/../../"),
		Entry("a scheme", "https://"),
	)

	DescribeTable("a placeholder a template fills in (panel round 18, Q7)",
		func(target string, broken bool) {
			want := BeEmpty()
			if broken {
				want = HaveLen(1)
			}
			Expect(brokenIn(agentsTree("[a](<"+target+">)\n", nil))).To(want)
		},
		Entry("${…}", "${DOCS}/x.md", false),
		Entry("{{…}}", "docs/{{ name }}.md", false),
		Entry("${ with no }", "${DOCS/x.md", true),
		Entry("} before ${", "a}/${b.md", true),
		Entry("{{ with one }", "{{a}/x.md", true),
		Entry("a $ alone", "$DOCS/x.md", true),
		Entry("one pair of braces", "{a}/x.md", true),
	)

	It("leaves out an address whose scheme only its decoded form shows", func() {
		expectNoFindings(runOnce(doctor.Input{FS: agentsTree(`[a](https\://x.y/z) [b](mailto&colon;x@y.z)`, nil)}))
	})

	DescribeTable("a colon that ends no scheme, wherever it is, leaves the target a relative path",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")\n", nil))).To(Equal([]string{target}))
		},
		Entry("after a slash", "docs/a:b.md"),
		Entry("after a digit at the start", "1a:b.md"),
		Entry("after a character no scheme holds", "a_b:c.md"),
		Entry("at the start", ":a.md"),
		Entry("no colon, but a ~ that no slash follows", "~draft.md"),
	)

	It("a link that leads outside the tree through a symbolic link", func() {
		expectNoFindings(runOnce(doctor.Input{FS: agentsTree("[a](shared/gone.md)", fstest.MapFS{"shared": link("../shared")})}))
	})

	DescribeTable("a target in code or in an HTML comment",
		func(content string) {
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree(content, nil)}))
		},
		Entry("a code span", "Write `[a](gone.md)` like this.\n"),
		Entry("a code span as the target", "[a](`gone.md`)\n"),
		Entry("a fenced block", "```md\n[a](gone.md)\n```\n"),
		Entry("a tilde fence", "~~~\n[a](gone.md)\n~~~\n"),
		Entry("a comment", "<!-- [a](gone.md) -->\n"),
		Entry("a comment over several lines", "<!--\nold:\n\n[a](gone.md)\n-->\n"),
	)

	DescribeTable("code or a comment hides only what is inside it",
		func(content string) {
			Expect(brokenIn(agentsTree(content, nil))).To(Equal([]string{"gone.md"}))
		},
		Entry("after a fenced block", "```\n[a](x.md)\n```\n[a](gone.md)\n"),
		Entry("a code span as the link's text", "[`gone.md`](gone.md)\n"),
		Entry("after a code span", "`[a](x.md)` [a](gone.md)\n"),
		Entry("after a comment", "<!-- [a](x.md) --> [a](gone.md)\n"),
		Entry("a comment opener in a code span", "`<!--` [a](gone.md) `-->`\n"),
	)

})
