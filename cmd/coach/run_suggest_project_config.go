package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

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

// goSuggestNonInteractiveRefusal sends the run to a person, because an agent whose shell has CI set would read its own shell
// as a terminal and be refused again, then names the scan to rerun; a path other than the default is read by a scan only
// with --project-config, so the rerun names it.
func goSuggestNonInteractiveRefusal(f codesignalFlags) string {
	command := []string{"coach", "codesignal", "--baseline", "--suggest-project-config"}
	rerun := []string{"coach", "codesignal", "--baseline"}
	path := configauthoring.DefaultSuggestConfigRel
	if f.outputSet {
		command = append(command, "--output", f.output)
		path = filepath.Clean(f.output)
		if path != configauthoring.DefaultSuggestConfigRel {
			rerun = append(rerun, "--project-config", f.output)
		}
	}
	return fmt.Sprintf("coach codesignal --baseline --suggest-project-config: %s; refusing to write a policy config. Ask a person to run this in a terminal where CI is unset, without --no-interactive: %s\nThen review and commit %s, and rerun your scan here (for example: %s).\n",
		nonInteractiveReason, displayCommand(command), displayCommand([]string{path}), displayCommand(rerun))
}

// displayCommand is words as one shell command line, unless one of them would put a control character on the terminal;
// then each word is shown in Go syntax instead.
func displayCommand(words []string) string {
	if !slices.ContainsFunc(words, func(word string) bool { return !shellword.Printable(word) }) {
		return shellword.Join(words)
	}
	shown := make([]string, len(words))
	for i, word := range words {
		shown[i] = shellword.Display(word)
	}
	return strings.Join(shown, " ")
}
