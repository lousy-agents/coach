package validationtasks

import (
	"os"
	"path/filepath"
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v4"
)

type goreleaserBuild struct {
	ID     string   `yaml:"id"`
	Goos   []string `yaml:"goos"`
	Goarch []string `yaml:"goarch"`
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
})
