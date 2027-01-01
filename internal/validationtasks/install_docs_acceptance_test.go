package validationtasks

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v4"
)

const coachOnNPM = "@lousy-agents/coach"

var anyShellBlock = regexp.MustCompile("(?s)```sh\n(.*?)```")

// installCommands returns the commands of a page's Install section, in the order a reader meets them.
func installCommands(page string) []string {
	GinkgoHelper()
	content := readRepoFile(page)
	_, section, found := strings.Cut(content, "\n## Install\n")
	Expect(found).To(BeTrue(), "%s has no Install section", page)
	section, _, _ = strings.Cut(section, "\n## ")
	var commands []string
	for _, block := range anyShellBlock.FindAllStringSubmatch(section, -1) {
		for _, line := range strings.Split(block[1], "\n") {
			if line = strings.TrimSpace(line); line != "" {
				commands = append(commands, line)
			}
		}
	}
	return commands
}

var _ = Describe("the install instructions", func() {
	DescribeTable("start with npm and hold every way to install that a reader is told of",
		func(page string) {
			commands := installCommands(page)

			Expect(commands).NotTo(BeEmpty())
			Expect(commands[0]).To(Equal("npm install -g " + coachOnNPM))
			Expect(commands).To(ContainElements(
				"npm install -D "+coachOnNPM,
				HavePrefix("npx "+coachOnNPM+" "),
				ContainSubstring("mise use -g github:lousy-agents/coach@v"),
				HavePrefix("go install github.com/lousy-agents/coach/cmd/coach@"),
			))
		},
		Entry("in the README", "README.md"),
		Entry("in the CLI contract", "docs/cli-codesignal.md"),
	)

	DescribeTable("never name the unrelated npm package coach",
		func(page string) {
			content := readRepoFile(page)

			Expect(content).NotTo(MatchRegexp(`(npx|bunx|(npm|pnpm|yarn|bun) (install|i|add|exec|dlx|x))( -\S+)* coach(@\S+)?([\s\x60]|$)`))
		},
		Entry("in the README", "README.md"),
		Entry("in the CLI contract", "docs/cli-codesignal.md"),
	)

	It("match the answers that the first-run bug form offers", func() {
		content := readRepoFile(".github/ISSUE_TEMPLATE/first-run-failure.yml")
		var form struct {
			Body []struct {
				ID         string `yaml:"id"`
				Attributes struct {
					Options []string `yaml:"options"`
				} `yaml:"attributes"`
			} `yaml:"body"`
		}
		Expect(yaml.Unmarshal([]byte(content), &form)).To(Succeed())

		var options []string
		for _, field := range form.Body {
			if field.ID == "install" {
				options = field.Attributes.Options
			}
		}

		Expect(options).To(ContainElements(ContainSubstring("npm"), ContainSubstring("npx"), ContainSubstring("go install"), ContainSubstring("mise")))
	})
})
