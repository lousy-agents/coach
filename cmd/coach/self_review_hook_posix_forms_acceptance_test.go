package main

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	gnuAlternation     = regexp.MustCompile(`(^|[^\\])(\\\\)*\\[|+?]`)
	escapeInBracket    = regexp.MustCompile(`\[[^\]]*\\[nt][^\]]*\]`)
	sedOrGrepStatement = regexp.MustCompile(`(^|[^A-Za-z0-9_])(sed|grep) `)
)

// posixProblems is every form of the script's sed and grep commands that POSIX does not define and GNU does, which a Mac's
// BSD sed or busybox refuses (GitHub issue #973).
func posixProblems(script string) []string {
	var problems []string
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") || !sedOrGrepStatement.MatchString(line) {
			continue
		}
		switch {
		case strings.Count(line, "'")%2 != 0:
			problems = append(problems, "an expression across lines: "+line)
		case gnuAlternation.MatchString(line):
			problems = append(problems, `a GNU alternation or repetition (\|, \+, \?): `+line)
		case escapeInBracket.MatchString(line):
			problems = append(problems, "an escape in a bracket expression: "+line)
		}
	}
	return problems
}

// The hook is copied onto macOS, whose sed is BSD's, and onto busybox: a sed or grep form that only GNU defines (GitHub
// issue #973) works in CI and fails there. A row inserts one such form into the documented script and expects it to be
// named, so that the guard bans the class and not the forms it was first written against.
var _ = Describe("the documented self-review hook uses only the sed and grep forms POSIX defines (GitHub issue #999)", func() {
	It("holds no such form as it is", func() {
		Expect(posixProblems(docsHookScript())).To(BeEmpty())
	})

	DescribeTable("names a GNU-only form inserted into the script",
		func(inserted string) {
			script := docsHookScript() + "\n" + inserted + "\n"

			Expect(posixProblems(script)).NotTo(BeEmpty(), "%s is not named", inserted)
		},
		Entry("an expression across lines (a backslash-newline in a pattern)", "x=$(printf a | sed 's/a/\\\nb/')"),
		Entry(`\| in a sed pattern`, `x=$(printf a | sed 's/a\|b/c/')`),
		Entry(`\+ in a sed pattern`, `x=$(printf a | sed 's/a\+/c/')`),
		Entry(`\? in a sed pattern`, `x=$(printf a | sed 's/a\?/c/')`),
		Entry(`\| in a grep -e pattern`, `x=$(printf a | grep -e 'a\|b')`),
		Entry(`\| in a grep -E pattern`, `x=$(printf a | grep -E 'a\|b')`),
		Entry(`\n in a bracket expression`, `x=$(printf a | sed 's/[\n]/ /g')`),
		Entry(`\t in a bracket expression`, `x=$(printf a | sed 's/[\t]/ /g')`),
		Entry(`\n in a sed replacement`, `x=$(printf a | sed 's/a/\n/')`),
		Entry(`\n in a sed pattern`, `x=$(printf a | sed 's/a\n/b/')`),
		Entry(`\t in a sed replacement`, `x=$(printf a | sed 's/a/\t/')`),
		Entry(`\t in a sed pattern`, `x=$(printf a | sed 's/a\t/b/')`),
		Entry(`\n in a grep pattern`, `x=$(printf a | grep 'a\nb')`),
		Entry("sed -r", `x=$(printf a | sed -r 's/(a)/\1/')`),
		Entry("sed -E", `x=$(printf a | sed -E 's/(a)/\1/')`),
		Entry("sed -i", `sed -i 's/a/b/' /dev/null`),
		Entry("sed --in-place", `sed --in-place 's/a/b/' /dev/null`),
		Entry("sed -s", `x=$(printf a | sed -s 's/a/b/')`),
		Entry(`\s in a sed pattern`, `x=$(printf a | sed 's/\s/ /g')`),
		Entry(`\w in a sed pattern`, `x=$(printf a | sed 's/\w/x/g')`),
		Entry(`\b in a sed pattern`, `x=$(printf a | sed 's/\ba/x/g')`),
		Entry(`\d in a sed pattern`, `x=$(printf a | sed 's/\d/x/g')`),
		Entry(`\s in a grep pattern`, `x=$(printf a | grep 'a\s')`),
		Entry("grep -P", `x=$(printf a | grep -P 'a')`),
		Entry("grep -r", `grep -r a /dev/null`),
		Entry("grep -z", `x=$(printf a | grep -z a)`),
	)

	DescribeTable("does not name a form POSIX defines",
		func(statement string) {
			script := docsHookScript() + "\n" + statement + "\n"

			Expect(posixProblems(script)).To(BeEmpty(), "%s is named", statement)
		},
		Entry("an escaped backslash before an n", `x=$(printf a | sed 's/\\n/ /g')`),
		Entry("an escape of a bracket expression's end", `x=$(printf a | sed 's/\\[nrt]/ /g')`),
		Entry("tr with \\n, which is not a sed expression", `x=$(printf a | tr '\n' ' ' | sed 's/a/b/')`),
		Entry("grep -o, the one form of the script not in POSIX 2008 that BSD grep and busybox have", `x=$(printf a | grep -o 'a')`),
		Entry("grep -c, -e, -v and -n", `x=$(printf a | grep -c -e a -v -n)`),
		Entry("sed -n and -e", `x=$(printf a | sed -n -e 's/a/b/p')`),
		Entry("a bounded repetition and a group", `x=$(printf a | sed 's/\(a\)\{1,\}/b/')`),
	)
})
