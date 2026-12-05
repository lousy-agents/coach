package main

import "github.com/lousy-agents/coach/internal/codesignalcli/shellword"

const defaultPolicyFile = ".lousy-agents/coach.json"

// authoringRefusalNextStep is what a refused guided session says to do instead: run it once in a terminal, commit the file it
// writes, and rerun. A policy asked for at another path is that path in the command, the commit, and the rerun.
func authoringRefusalNextStep(f codesignalFlags) string {
	const command = "Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config"
	if !f.outputSet || f.output == "" {
		return command + ". Then commit " + defaultPolicyFile + " and rerun: coach codesignal --baseline."
	}
	file := shellword.Word(f.output)
	return command + " --output " + file + ". Then commit " + file + " and rerun: coach codesignal --baseline --project-language typescript --project-config " + file + "."
}
