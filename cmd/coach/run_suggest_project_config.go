package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	"github.com/lousy-agents/coach/internal/codesignalcli/terminal"
)

func runSuggestForLanguage(dir string, f codesignalFlags, stdout, stderr *os.File, ports scanPorts) int {
	if f.projectLanguage == "typescript" {
		return runAuthorProjectConfigTypeScript(dir, f, stdout, stderr, ports)
	}
	return runSuggestProjectConfig(dir, f, stdout, stderr)
}

// runSuggestProjectConfig refuses a non-interactive invocation before it writes anything: the file it writes is the
// policy the next scan reads, so an unattended run must not author it with no person reading it first (#1171). CI and
// --no-interactive are the early signals; stdin being a terminal is the backstop, because an agent can unset a variable
// in its own shell but cannot give itself a terminal by doing so.
func runSuggestProjectConfig(dir string, f codesignalFlags, stdout, stderr *os.File) int {
	if nonInteractiveRequested(f) || !terminal.HasControllingTerminal(os.Stdin) {
		fmt.Fprint(stderr, goSuggestNonInteractiveRefusal(dir, f))
		return 2
	}
	result := configauthoring.Suggest(dir, f.output, f.outputSet)
	if len(result.Envelope) > 0 {
		if _, writeErr := stderr.Write(result.Envelope); writeErr != nil {
			fmt.Fprintf(stderr, "coach codesignal: writing diagnostic: %s\n", writeErr)
			return 1
		}
	}
	if result.ExitCode == 0 && len(result.Candidate) > 0 {
		if _, writeErr := stdout.Write(result.Candidate); writeErr != nil {
			fmt.Fprintf(stderr, "coach codesignal: writing candidate: %s\n", writeErr)
			return 1
		}
	}
	return result.ExitCode
}
