package main

import "github.com/lousy-agents/coach/pkg/codesignal"

func projectChangesOfRule(report *codesignal.Report, ruleID string) []codesignal.ProjectChange {
	var changes []codesignal.ProjectChange
	for _, change := range report.ProjectChanges {
		if change.RuleID == ruleID {
			changes = append(changes, change)
		}
	}
	return changes
}

func projectLayerViolations(report *codesignal.Report) []codesignal.ProjectChange {
	return projectChangesOfRule(report, "architecture.layer_violation")
}

func bypassChanges(report *codesignal.Report) []codesignal.ProjectChange {
	return projectChangesOfRule(report, "architecture.layer_bypass")
}
