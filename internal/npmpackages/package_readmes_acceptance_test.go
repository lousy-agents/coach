package npmpackages_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const repositoryFiles = "https://github.com/lousy-agents/coach/blob/main/"

var (
	markdownLink    = regexp.MustCompile(`\]\(([^)]+)\)`)
	markdownHeading = regexp.MustCompile(`(?m)^#+ +(.+)$`)
	codeBlock       = regexp.MustCompile("(?ms)^```.*?^```$")
	notInAnchors    = regexp.MustCompile(`[^\p{L}\p{N} _-]`)
)

func readmeOf(name string) string {
	return string(released.packages[name].files["README.md"].body)
}

func linksIn(markdown string) []string {
	var links []string
	for _, match := range markdownLink.FindAllStringSubmatch(markdown, -1) {
		links = append(links, match[1])
	}
	return links
}

// anchorsIn returns the anchors that GitHub gives the headings of a page.
func anchorsIn(markdown string) []string {
	var anchors []string
	for _, match := range markdownHeading.FindAllStringSubmatch(codeBlock.ReplaceAllString(markdown, ""), -1) {
		text := notInAnchors.ReplaceAllString(strings.ToLower(match[1]), "")
		anchors = append(anchors, strings.ReplaceAll(text, " ", "-"))
	}
	return anchors
}

func expectInRepository(target string) {
	GinkgoHelper()
	path, anchor, hasAnchor := strings.Cut(target, "#")
	page, err := os.ReadFile(filepath.Join("..", "..", path))
	Expect(err).NotTo(HaveOccurred(), target)
	if hasAnchor {
		Expect(anchorsIn(string(page))).To(ContainElement(anchor), target)
	}
}

var _ = Describe("the page that npm shows for each package", func() {
	It("comes from a README that everyone can read", func() {
		for name, packed := range released.packages {
			Expect(packed.files).To(HaveKey("README.md"), name)
			Expect(packed.files["README.md"].mode).To(BeEquivalentTo(0o644), name)
		}
	})

	It("tells a newcomer how to try coach, install it, and run it", func() {
		readme := readmeOf(mainPackage)

		Expect(readme).To(HavePrefix("# coach\n"))
		Expect(readme).To(ContainSubstring("\nnpx @lousy-agents/coach codesignal --baseline --top 10\n"))
		Expect(readme).To(ContainSubstring("\nnpm install -g @lousy-agents/coach\n"))
		Expect(readme).To(ContainSubstring("\nnpm install -D @lousy-agents/coach\n"))
		Expect(readme).To(ContainSubstring("\ncoach codesignal --worktree\n"))
	})

	It("names the Node version that the package asks for", func() {
		engines := released.packages[mainPackage].manifest["engines"].(map[string]any)
		oldest, isMinimum := strings.CutPrefix(engines["node"].(string), ">=")

		Expect(isMinimum).To(BeTrue(), "engines: %v", engines)
		Expect(readmeOf(mainPackage)).To(ContainSubstring("Node " + oldest + " or later"))
	})

	It("never tells anyone to run or install the package named only coach, which is a stranger's", func() {
		for name := range released.packages {
			Expect(readmeOf(name)).NotTo(MatchRegexp(`\b(npx|bunx|dlx|exec|install|add|i|x) (-\S+ )*coach\b`), name)
		}
	})

	It("sends people from a platform package to the package to install", func() {
		for _, build := range platformBuilds {
			readme := readmeOf(platformPackage(build.target))

			Expect(readme).To(ContainSubstring("(https://www.npmjs.com/package/"+mainPackage+")"), build.target)
			Expect(readme).To(ContainSubstring("\nnpm install -g "+mainPackage+"\n"), build.target)
		}
	})

	It("links only to full addresses, and to files and headings that the repository has", func() {
		for name := range released.packages {
			readme := readmeOf(name)
			Expect(readme).NotTo(MatchRegexp(`(?m)<a |<img |^\[[^\]]+\]:`), "%s: a link in a form that this spec does not check", name)
			links := linksIn(readme)
			Expect(links).NotTo(BeEmpty(), name)
			for _, link := range links {
				Expect(link).To(HavePrefix("https://"), name)
				if target, inRepository := strings.CutPrefix(link, repositoryFiles); inRepository {
					expectInRepository(target)
				}
			}
		}
	})
})
