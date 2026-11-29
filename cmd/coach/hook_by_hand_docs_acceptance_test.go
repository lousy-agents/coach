package main

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// hookScriptPathLiteral matches the path a command in the hook-by-hand block runs the script from.
var hookScriptPathLiteral = regexp.MustCompile(`\bsh (\S+)`)

// hookByHandStep is the "Test the hook by hand" step: the prose before its command block, and the block's commands.
func hookByHandStep() (prose, commands string) {
	GinkgoHelper()
	_, afterHeading, found := strings.Cut(repositoryText("docs/cli-codesignal.md"), "### Test the hook by hand\n")
	Expect(found).To(BeTrue(), "the hook-by-hand heading is missing")
	section, _, _ := strings.Cut(afterHeading, "\n## ")
	prose, afterFence, found := strings.Cut(section, "```sh\n")
	Expect(found).To(BeTrue(), "the hook-by-hand command block is missing")
	commands, _, _ = strings.Cut(afterFence, "```\n")
	return prose, commands
}

var _ = Describe("the 'Test the hook by hand' step runs only a script path it saves first, so it works in any repository (#980)", func() {
	It("names, before its command block, a save of the script to each path a command runs it from", func() {
		prose, commands := hookByHandStep()

		paths := hookScriptPathLiteral.FindAllStringSubmatch(commands, -1)
		Expect(paths).NotTo(BeEmpty(), "no command in the step runs the script")
		for _, match := range paths {
			Expect(prose).To(MatchRegexp(`[Ss]ave .*`+regexp.QuoteMeta("`"+match[1]+"`")), "the step runs %s without saving it first", match[1])
		}
	})
})
