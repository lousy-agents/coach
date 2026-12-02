package main

import (
	"encoding/json"

	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// projectChangeView is a project change as the JSON report carries it, read without the Go type so a row can assert a key
// the type does not declare yet.
type projectChangeView struct {
	RuleID        string `json:"rule_id"`
	SourceScope   string `json:"source_scope"`
	PrimaryAnchor struct {
		Path string `json:"path"`
	} `json:"primary_anchor"`
}

func projectChangesOf(stdout []byte, rule string) []projectChangeView {
	var report struct {
		ProjectChanges []projectChangeView `json:"project_changes"`
	}
	ExpectWithOffset(1, json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.400s", stdout)
	var found []projectChangeView
	for _, change := range report.ProjectChanges {
		if change.RuleID == rule {
			found = append(found, change)
		}
	}
	return found
}

func projectChangePaths(changes []projectChangeView) []string {
	paths := []string{}
	for _, change := range changes {
		paths = append(paths, change.PrimaryAnchor.Path)
	}
	return paths
}

// excludedFiles is how many files the report's coverage lists as left out for a reason in a language.
func excludedFiles(report *codesignal.Report, reason, language string) int {
	for _, group := range report.Coverage.Excluded {
		if group.Reason == reason && group.Language == language {
			return group.Count
		}
	}
	return 0
}
