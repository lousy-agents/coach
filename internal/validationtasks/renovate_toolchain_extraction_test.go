package validationtasks

import (
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/gomega"
)

// extractedVersions runs every custom regex manager whose file patterns match
// path over content, as Renovate would, and returns each extracted
// currentValue under its manager's depName.
func extractedVersions(config renovateToolchainConfig, path, content string) map[string][]string {
	extracted := map[string][]string{}
	for _, manager := range config.CustomManagers {
		if manager.CustomType != "regex" || !matchesAnyFilePattern(manager.ManagerFilePatterns, path) {
			continue
		}
		extracted[manager.DepNameTemplate] = append(extracted[manager.DepNameTemplate], currentValues(manager.MatchStrings, content)...)
	}
	return extracted
}

func currentValues(patterns []string, content string) []string {
	var values []string
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		for _, match := range re.FindAllStringSubmatch(content, -1) {
			values = append(values, match[re.SubexpIndex("currentValue")])
		}
	}
	return values
}

func miseToolPin(miseToml, tool string) string {
	match := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(tool) + ` = "([^"]*)"`).FindStringSubmatch(miseToml)
	Expect(match).NotTo(BeNil(), "mise.toml shall pin %s", tool)
	return match[1]
}

func majorOf(version string) int {
	major, err := strconv.Atoi(strings.SplitN(strings.TrimPrefix(version, "v"), ".", 2)[0])
	Expect(err).NotTo(HaveOccurred())
	return major
}

func matchesAnyFilePattern(patterns []string, path string) bool {
	for _, pattern := range patterns {
		if strings.HasPrefix(pattern, "/") && strings.HasSuffix(pattern, "/") && regexp.MustCompile(pattern[1:len(pattern)-1]).MatchString(path) {
			return true
		}
	}
	return false
}
