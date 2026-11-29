package main

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The hook is copied onto macOS, whose sed is BSD's, and onto busybox: a sed or grep form that only GNU defines (GitHub
// issue #973) works in CI and fails there.
var _ = Describe("the documented self-review hook uses only the sed and grep forms POSIX defines (GitHub issue #999)", func() {
	scriptLines := func() []string {
		GinkgoHelper()
		var lines []string
		for _, line := range strings.Split(docsHookScript(), "\n") {
			if trimmed := strings.TrimSpace(line); !strings.HasPrefix(trimmed, "#") && (strings.Contains(line, "sed ") || strings.Contains(line, "grep ")) {
				lines = append(lines, line)
			}
		}
		Expect(lines).NotTo(BeEmpty())
		return lines
	}

	It("writes no sed expression across lines, because a backslash-newline in a pattern is not defined", func() {
		for _, line := range scriptLines() {
			Expect(strings.Count(line, "'")%2).To(Equal(0), "a quoted expression is left open at the end of the line: %s", line)
		}
	})

	It("uses no \\|, \\+ or \\? in an expression, which are GNU's alternation and repetition", func() {
		extension := regexp.MustCompile(`(^|[^\\])(\\\\)*\\[|+?]`)
		for _, line := range scriptLines() {
			Expect(extension.MatchString(line)).To(BeFalse(), "a GNU-only form: %s", line)
		}
	})

	It("puts no \\n or \\t in a bracket expression, which POSIX reads as a backslash and a letter", func() {
		escapeInBracket := regexp.MustCompile(`\[[^\]]*\\[nt][^\]]*\]`)
		for _, line := range scriptLines() {
			Expect(escapeInBracket.MatchString(line)).To(BeFalse(), "an escape in a bracket: %s", line)
		}
	})
})
