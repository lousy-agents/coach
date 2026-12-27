package doctor_test

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what doctor says of the files that Claude Code 2.1.358 loaded and did not load (#1487, #1468)", func() {
	observed := readObservedImports()

	// What the report never says of a file that is there and that Claude Code does not load.
	unsaid := map[string]string{
		"- <rules>\n```\n@docs/x.md\n```\n":                                      "code",
		"<project>\n    <rules>\n\n    @docs/x.md\n\n    </rules>\n</project>\n": "code",
		"- <rules>\n~~~ @docs/x.md\n":                                            "code",
		"Intro text\n<div>a\n<pre>\n@docs/x.md\n---\n":                           "code",
		"Intro\n<p>`@docs/x.md`</p>\n---\n":                                      "code",
		"a\n\t\n```\n@docs/x.md\n```\n":                                          "code",
		"See @docs/x.md[1] now.\n":                                               "a [ that starts no footnote's mark",
		"@docs/x.md1@docs/y.md\n":                                                "an address or a version",
		"- a\n  - b\n\n  text ` @docs/x.md `\n":                                  "code",
		"- a\n  - b\n\n  text\n\n  more ` @docs/x.md `\n":                        "code",
		"<?x\n@docs/x.md\n?>\n":                                                  "an instruction",
		"<a title=\"@docs/x.md\">x</a>\nmore\n":                                  "a tag's attribute",
		"<div><code>@docs/x.md</code></div>\n":                                   "code",
		"<div>\n<pre>\n@docs/x.md\n</pre>\n</div>\n":                             "code",
		"<rules>\n<!-- @docs/x.md -->\n</rules>\n":                               "a comment",
		"<rules>\n<!--\n@docs/x.md\n-->\n</rules>\n":                             "a comment",
		"<rules>\nSee @src/app.ts:12.\n</rules>\n":                               "a line of code",
		"<rules>\n[a](@docs/x.md)\n</rules>\n":                                   "a link's address",
		"<rules>\n\n    @docs/x.md\n\n</rules>\n":                                "code",
		"<rules>\n`@docs/x.md`\n</rules>\n":                                      "code",
		"<rules>\n```\n@docs/x.md\n```\n</rules>\n":                              "code",
		"详见 `@docs/x.md`。\n":                                                     "code",
		"\"`@docs/x.md`\"\n":                                                     "code",
		"- 详见 ` @docs/x.md。`\n":                                                  "code",
		"详见 [规则](@docs/x.md)。\n":                                                 "a link's address",
		"&quot;@docs/x.md&quot;\n":                                               "a quote written as &quot;",
		"see &quot;the @docs/x.md&quot;\n":                                       "a quote written as &quot;",
	}

	saysWhy := map[string]bool{
		"text that touches a path": true, "letters after an apostrophe": true, "a line number after a path": true, "inside an HTML block": true,
		"a footnote's mark after a path": true, "two paths with no space between": true, "a colon and a name after a path": true,
		"a mark after a name with no extension": true, "a list or a tab before a tag": true, "text, then a tag, then an underline": true,
		"a line below a tag in a list item": true, "the note of a footnote's mark after a path": true,
		"two paths with other text between them": true, "a path after a name that is no file's": true, "a footnote's mark on a name with no extension": true,
	}

	for _, row := range observed.Texts {
		if readOtherwise[row.Text] != "" {
			continue
		}
		It(fmt.Sprintf("gives no finding on a file that it loads: %q", row.Text), func() {
			for _, subject := range subjectsOf(runOnce(doctor.Input{FS: row.tree()}), malformedImport) {
				named := func(loaded string) bool { return strings.HasPrefix(strings.TrimPrefix(subject, "./"), loaded) }

				Expect(slices.ContainsFunc(row.Loaded, named)).To(BeFalse(), "%q names a file that is loaded, whatever text follows the path", subject)
			}
		})
	}

	for _, row := range observed.Texts {
		if !saysWhy[row.About] || len(row.Loaded) > 0 {
			continue
		}
		It(fmt.Sprintf("says so where %s keeps it from loading (#1487, #1468): %q", row.About, row.Text), func() {
			said := subjectsOf(runOnce(doctor.Input{FS: row.tree()}), malformedImport)

			if unsaid[row.Text] != "" {
				Expect(said).To(BeEmpty(), "this row has a finding now: take it off the list for "+unsaid[row.Text])
				return
			}
			Expect(said).NotTo(BeEmpty())
		})
	}
})
