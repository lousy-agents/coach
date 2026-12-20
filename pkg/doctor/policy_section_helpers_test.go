package doctor_test

import (
	"regexp"
	"strings"
)

var backtickedName = regexp.MustCompile("`([A-Za-z_][A-Za-z0-9_]*)`")

// policyPackageName is the heading a package's section of the compatibility policy carries.
func policyPackageName(dir string) string {
	if dir == "." {
		return "pkg/doctor"
	}
	return "pkg/doctor/" + dir
}

func policySection(policy, pkg string) string {
	_, rest, found := strings.Cut(policy, "### `"+pkg+"`\n")
	if !found {
		return ""
	}
	section, _, _ := strings.Cut(rest, "\n### ")
	return section
}

// policyListedNames are the backticked names in the first cell of each table row in a package's section. A name
// that only the section's prose mentions is not listed.
func policyListedNames(policy, pkg string) map[string]bool {
	listed := map[string]bool{}
	for _, line := range strings.Split(policySection(policy, pkg), "\n") {
		for _, match := range backtickedName.FindAllStringSubmatch(firstTableCell(line), -1) {
			listed[match[1]] = true
		}
	}
	return listed
}

func firstTableCell(line string) string {
	cells := strings.Split(line, "|")
	if !strings.HasPrefix(line, "|") || len(cells) < 3 {
		return ""
	}
	return cells[1]
}
