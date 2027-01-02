package validationtasks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type renovateMiseConfig struct {
	CustomManagers []struct {
		CustomType          string   `json:"customType"`
		ManagerFilePatterns []string `json:"managerFilePatterns"`
		MatchStrings        []string `json:"matchStrings"`
		DepNameTemplate     string   `json:"depNameTemplate"`
		DatasourceTemplate  string   `json:"datasourceTemplate"`
	} `json:"customManagers"`
	PackageRules []struct {
		MatchPackageNames []string `json:"matchPackageNames"`
		GroupName         string   `json:"groupName"`
	} `json:"packageRules"`
}

var _ = Describe("Renovate jdx/mise workflow updates", func() {
	When("jdx/mise is upgraded", func() {
		It("tracks jdx/mise-action version pins in every workflow that uses jdx/mise-action", func() {
			rawConfig, err := os.ReadFile(filepath.Join("..", "..", "renovate.json"))
			Expect(err).NotTo(HaveOccurred())
			var config renovateMiseConfig
			Expect(json.Unmarshal(rawConfig, &config)).To(Succeed())

			rawToml, err := os.ReadFile(filepath.Join("..", "..", "mise.toml"))
			Expect(err).NotTo(HaveOccurred())
			minVersion := miseTomlMinVersion(string(rawToml))
			Expect(minVersion).NotTo(BeEmpty())

			workflowsDir := filepath.Join("..", "..", ".github", "workflows")
			workflows, err := readWorkflowDocuments(workflowsDir)
			Expect(err).NotTo(HaveOccurred())

			workflowMatchers := collectMiseWorkflowMatchers(config)
			Expect(workflowMatchers).NotTo(BeEmpty(), "renovate.json must track jdx/mise-action version pins in workflows")

			matchedWorkflows := 0
			distinctPins := make(map[string]bool)
			for _, wf := range workflows {
				expectedSteps := countMiseActionSteps(wf)
				if expectedSteps == 0 {
					continue
				}
				matchedWorkflows++
				relPath := filepath.ToSlash(filepath.Join(".github", "workflows", wf.name))
				rawWorkflow, err := os.ReadFile(filepath.Join(workflowsDir, wf.name))
				Expect(err).NotTo(HaveOccurred())

				extracted := extractMatchedVersions(workflowMatchers, relPath, string(rawWorkflow))
				for jobName, job := range wf.parsed.Jobs {
					for _, step := range job.Steps {
						if version, ok := stepWithString(step, "version"); ok && isMiseActionUses(step.Uses) && !isRealMiseLeg(jobName) {
							distinctPins[version] = true
						}
					}
				}
				Expect(extracted).To(HaveLen(expectedSteps),
					"renovate.json must match all %d jdx/mise-action step(s) in %s", expectedSteps, relPath)
				for _, got := range extracted {
					Expect(calverAtLeast(got, minVersion)).To(BeTrue(),
						"workflow pin %s must not be below mise.toml min_version %s", got, minVersion)
				}
			}
			Expect(distinctPins).To(HaveLen(1), "all workflows must pin the same jdx/mise-action version; found %v", distinctPins)
			Expect(matchedWorkflows).To(BeNumerically(">=", 2), "expected both ci.yml and release.yml to use jdx/mise-action")
			Expect(renovateGroupsPackage(config, "jdx/mise")).To(BeTrue(),
				"renovate.json must group jdx/mise updates so every workflow pin bumps together")
		})
	})
})

func renovateGroupsPackage(config renovateMiseConfig, pkg string) bool {
	for _, rule := range config.PackageRules {
		if strings.TrimSpace(rule.GroupName) == "" {
			continue
		}
		if slices.Contains(rule.MatchPackageNames, pkg) {
			return true
		}
	}
	return false
}

type compiledRenovateMatcher struct {
	filePatterns []*regexp.Regexp
	matchStrings []*regexp.Regexp
}

func collectMiseWorkflowMatchers(config renovateMiseConfig) []compiledRenovateMatcher {
	var out []compiledRenovateMatcher
	for _, manager := range config.CustomManagers {
		if manager.CustomType != "regex" || (manager.DepNameTemplate != "jdx/mise" && manager.DepNameTemplate != "jdx/mise-2026") {
			continue
		}
		var fileRes []*regexp.Regexp
		for _, raw := range manager.ManagerFilePatterns {
			re, err := regexp.Compile(strings.TrimSuffix(strings.TrimPrefix(raw, "/"), "/"))
			Expect(err).NotTo(HaveOccurred())
			fileRes = append(fileRes, re)
		}
		var matchRes []*regexp.Regexp
		for _, raw := range manager.MatchStrings {
			re, err := regexp.Compile(raw)
			Expect(err).NotTo(HaveOccurred())
			matchRes = append(matchRes, re)
		}
		out = append(out, compiledRenovateMatcher{filePatterns: fileRes, matchStrings: matchRes})
	}
	return out
}

func countMiseActionSteps(doc workflowDocument) int {
	count := 0
	for _, job := range doc.parsed.Jobs {
		for _, step := range job.Steps {
			if isMiseActionUses(step.Uses) {
				count++
			}
		}
	}
	return count
}

func extractMatchedVersions(matchers []compiledRenovateMatcher, relPath, content string) []string {
	var versions []string
	for _, m := range matchers {
		if !matchesAnyRegex(m.filePatterns, relPath) {
			continue
		}
		for _, re := range m.matchStrings {
			group := re.SubexpIndex("currentValue")
			if group <= 0 {
				continue
			}
			for _, match := range re.FindAllStringSubmatch(content, -1) {
				versions = append(versions, match[group])
			}
		}
	}
	return versions
}

func matchesAnyRegex(patterns []*regexp.Regexp, target string) bool {
	for _, re := range patterns {
		if re.MatchString(target) {
			return true
		}
	}
	return false
}
