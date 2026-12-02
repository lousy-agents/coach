package validationtasks

import (
	"encoding/json"
	"os"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const scaffoldFixturesGlob = "cmd/coach/testdata/scaffolds/**"

type renovateConfigForScaffolds struct {
	IgnorePaths  []string `json:"ignorePaths"`
	PackageRules []struct {
		MatchFileNames    []string `json:"matchFileNames"`
		MatchManagers     []string `json:"matchManagers"`
		MatchPackageNames []string `json:"matchPackageNames"`
		MatchUpdateTypes  []string `json:"matchUpdateTypes"`
		Enabled           *bool    `json:"enabled"`
	} `json:"packageRules"`
}

func readRenovateConfigForScaffolds() renovateConfigForScaffolds {
	data, err := os.ReadFile("../../renovate.json")
	Expect(err).NotTo(HaveOccurred())
	var config renovateConfigForScaffolds
	Expect(json.Unmarshal(data, &config)).To(Succeed())
	return config
}

// The scaffolds under cmd/coach/testdata/scaffolds are a generator's pinned output, byte for byte, which scaffolds-check
// compares with a fresh run. A dependency update there makes the fixture no longer what the generator wrote (#1227).
var _ = Describe("Renovate leaves the committed generator scaffolds as the generator wrote them (#1227)", func() {
	It("disables every update in the scaffold fixtures, for every manager and dependency", func() {
		config := readRenovateConfigForScaffolds()

		var disabling int
		for _, rule := range config.PackageRules {
			if !slices.Contains(rule.MatchFileNames, scaffoldFixturesGlob) {
				continue
			}
			disabling++
			Expect(rule.Enabled).NotTo(BeNil(), "the scaffold rule must set enabled explicitly")
			Expect(*rule.Enabled).To(BeFalse(), "the scaffold rule must disable updates")
			Expect(rule.MatchManagers).To(BeEmpty(), "a manager filter would let another manager update the fixtures")
			Expect(rule.MatchPackageNames).To(BeEmpty(), "a package filter would let other dependencies through")
			Expect(rule.MatchUpdateTypes).To(BeEmpty(), "an update-type filter would let other updates through")
		}
		Expect(disabling).To(Equal(1), "exactly one rule should disable updates in %s", scaffoldFixturesGlob)
	})

	It("keeps the ignored paths config:recommended sets, which an ignorePaths of its own would replace", func() {
		Expect(readRenovateConfigForScaffolds().IgnorePaths).To(BeNil())
	})
})
