package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// runSuggestProjectConfig refuses a non-interactive invocation before it reads anything, as the TypeScript form does:
// the file it writes is the policy the next scan reads, so an unattended run must not author it with no person reading
// it first (#1171). A piped invocation with neither signal still writes, because this form never prompts.
func runSuggestProjectConfig(dir string, f codesignalFlags, stdout, stderr *os.File) int {
	if nonInteractiveRequested(f) {
		fmt.Fprint(stderr, goSuggestNonInteractiveRefusal(f))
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

// goSuggestNonInteractiveRefusal names the command to run in a terminal, then the file to review and commit; a path
// other than the default is read by a scan only with --project-config, so the rerun names it.
func goSuggestNonInteractiveRefusal(f codesignalFlags) string {
	command := []string{"coach", "codesignal", "--baseline", "--suggest-project-config"}
	path, rerun := configauthoring.DefaultSuggestConfigRel, ""
	if f.outputSet {
		command = append(command, "--output", f.output)
		path = f.output
		if path != configauthoring.DefaultSuggestConfigRel {
			rerun = " with --project-config " + shellword.Word(path)
		}
	}
	return fmt.Sprintf("coach codesignal --baseline --suggest-project-config: %s; refusing to write a policy config. In a terminal, run: %s\nThen review, commit %s, rerun here%s.\n",
		nonInteractiveReason, shellword.Join(command), shellword.Display(path), rerun)
}
