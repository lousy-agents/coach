package validationtasks

import (
	"os"
	"path/filepath"
	"slices"
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v4"
)

type goreleaserIgnore struct {
	Goos   string `yaml:"goos"`
	Goarch string `yaml:"goarch"`
}

type goreleaserBuild struct {
	ID     string             `yaml:"id"`
	Goos   []string           `yaml:"goos"`
	Goarch []string           `yaml:"goarch"`
	Ignore []goreleaserIgnore `yaml:"ignore"`
}

type goreleaserArchive struct {
	IDs []string `yaml:"ids"`
}

type goreleaserConfig struct {
	Builds   []goreleaserBuild   `yaml:"builds"`
	Archives []goreleaserArchive `yaml:"archives"`
}

// archivedPlatforms lists the os/arch pairs that reach a release archive: a
// build that no archive names ships nothing.
func archivedPlatforms() []string {
	GinkgoHelper()

	body, err := os.ReadFile(filepath.Join("..", "..", ".goreleaser.yaml"))
	Expect(err).NotTo(HaveOccurred())
	return archivedPlatformsIn(body)
}

func archivedPlatformsIn(body []byte) []string {
	GinkgoHelper()

	var config goreleaserConfig
	Expect(yaml.Unmarshal(body, &config)).To(Succeed())

	archived := map[string]bool{}
	for _, archive := range config.Archives {
		for _, id := range archive.IDs {
			archived[id] = true
		}
	}
	var platforms []string
	for _, build := range config.Builds {
		if !archived[build.ID] {
			continue
		}
		for _, goos := range build.Goos {
			for _, goarch := range build.Goarch {
				if slices.Contains(build.Ignore, goreleaserIgnore{Goos: goos, Goarch: goarch}) {
					continue
				}
				platforms = append(platforms, goos+"/"+goarch)
			}
		}
	}
	sort.Strings(platforms)
	return platforms
}

var _ = Describe("release archive platforms", func() {
	When("GoReleaser builds the release archives", func() {
		It("archives every supported platform, including linux/arm64", func() {
			Expect(archivedPlatforms()).To(ConsistOf(
				"darwin/amd64", "darwin/arm64",
				"linux/amd64", "linux/arm64",
				"windows/amd64",
			))
		})
	})

	When("a build ignores an os/arch pair", func() {
		It("does not count the ignored pair as archived", func() {
			body := []byte(`
builds:
  - id: coach
    goos: [linux, windows]
    goarch: [amd64, arm64]
    ignore:
      - goos: windows
        goarch: arm64
archives:
  - ids: [coach]
`)
			Expect(archivedPlatformsIn(body)).To(ConsistOf("linux/amd64", "linux/arm64", "windows/amd64"))
		})
	})
})
