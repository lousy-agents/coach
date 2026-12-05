package validationtasks

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const scaffoldFixturesGlob = "cmd/coach/testdata/scaffolds/**"

type renovateConfigForScaffolds struct {
	Extends             []string         `json:"extends"`
	IgnorePaths         []string         `json:"ignorePaths"`
	VulnerabilityAlerts map[string]any   `json:"vulnerabilityAlerts"`
	PackageRules        []map[string]any `json:"packageRules"`
}

func readRenovateConfigForScaffolds() renovateConfigForScaffolds {
	data, err := os.ReadFile("../../renovate.json")
	Expect(err).NotTo(HaveOccurred())
	var config renovateConfigForScaffolds
	Expect(json.Unmarshal(data, &config)).To(Succeed())
	return config
}

// vulnerabilityAlertPresets are the Renovate presets that turn vulnerability alerts on, which the top-level
// vulnerabilityAlerts key does not show when they arrive through extends.
var vulnerabilityAlertPresets = []string{"security:only-security-updates", ":enableVulnerabilityAlerts"}

func enablesVulnerabilityAlerts(preset string) bool {
	return slices.ContainsFunc(vulnerabilityAlertPresets, func(enabling string) bool {
		return preset == enabling || strings.HasPrefix(preset, enabling+"(") || strings.HasPrefix(preset, enabling+"WithLabel")
	})
}

// scaffoldRuleIndex is the index of the one package rule that names the scaffold fixtures.
func scaffoldRuleIndex(rules []map[string]any) int {
	GinkgoHelper()
	index := -1
	for i, rule := range rules {
		names, _ := rule["matchFileNames"].([]any)
		if slices.Contains(names, any(scaffoldFixturesGlob)) {
			Expect(index).To(Equal(-1), "exactly one rule should name %s", scaffoldFixturesGlob)
			index = i
		}
	}
	Expect(index).NotTo(Equal(-1), "a rule should name %s", scaffoldFixturesGlob)
	return index
}

// The scaffolds under cmd/coach/testdata/scaffolds are a generator's pinned output, byte for byte, which scaffolds-check
// compares with a fresh run. A dependency update there makes the fixture no longer what the generator wrote (#1227).
var _ = Describe("Renovate leaves the committed generator scaffolds as the generator wrote them (#1227)", func() {
	It("disables every update in the scaffold fixtures, with no matcher that narrows the rule", func() {
		rules := readRenovateConfigForScaffolds().PackageRules
		rule := rules[scaffoldRuleIndex(rules)]

		Expect(rule["enabled"]).To(Equal(false), "the scaffold rule must disable updates")
		Expect(slices.Sorted(maps.Keys(rule))).To(Equal([]string{"description", "enabled", "matchFileNames"}),
			"any other matcher or exclusion (matchManagers, matchDatasources, matchDepTypes, matchCurrentVersion, exclude*) would let updates through")
	})

	It("is the last package rule, so no later rule re-enables what it disables", func() {
		rules := readRenovateConfigForScaffolds().PackageRules
		index := scaffoldRuleIndex(rules)

		for _, later := range rules[index+1:] {
			Expect(later["enabled"]).NotTo(Equal(true), "a later rule re-enables updates: %v", later)
		}
		Expect(index).To(Equal(len(rules)-1), "Renovate applies package rules in order, so a rule after it could override it")
	})

	It("keeps the ignored paths config:recommended sets, which an ignorePaths of its own would replace", func() {
		Expect(readRenovateConfigForScaffolds().IgnorePaths).To(BeNil())
	})

	It("does not turn vulnerability alerts on, which would open update PRs past the disabled rule", func() {
		Expect(readRenovateConfigForScaffolds().VulnerabilityAlerts["enabled"]).NotTo(Equal(true))
	})

	It("extends no preset that turns vulnerability alerts on", func() {
		Expect(slices.DeleteFunc(readRenovateConfigForScaffolds().Extends, func(preset string) bool {
			return !enablesVulnerabilityAlerts(preset)
		})).To(BeEmpty())
	})
})
