package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
)

// typeScriptTestPatternsOf is the extra test patterns the scan's policy declares. The policy already passed
// projectconfig.Parse when it was selected, so a document that no longer parses declares none.
func typeScriptTestPatternsOf(project *codesignalcli.ProjectAnalysis) []string {
	if project == nil || len(project.Config) == 0 {
		return nil
	}
	config, err := projectconfig.Parse(project.Config)
	if err != nil {
		return nil
	}
	return config.TypeScriptTestPatterns
}
