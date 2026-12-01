package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// reportAuthoringResult translates one AuthorProjectConfig session outcome
// into the process's exit code. A declined/cancelled session and every
// failure mode share exit 2, the same usage/discovery-failure exit code
// --suggest-project-config already uses; only Approved with no validation,
// existing-target, or write error is success. The approved candidate itself
// has already reached stdout or disk inside AuthorProjectConfig -- there is
// nothing left to write here.
func reportAuthoringResult(result configauthoring.Result, stderr *os.File) int {
	if !result.Approved {
		fmt.Fprintf(stderr, "%s: authoring was cancelled or not approved; no policy config was written\n", authorTSUsagePrefix)
		return 2
	}
	if result.ValidationError != nil {
		fmt.Fprintf(stderr, "%s: %s\n", authorTSUsagePrefix, result.ValidationError)
		return 2
	}
	if result.OutputExists {
		fmt.Fprintf(stderr, "%s: --output target already exists\n", authorTSUsagePrefix)
		return 2
	}
	if result.WriteError != nil {
		fmt.Fprintf(stderr, "%s: %s\n", authorTSUsagePrefix, result.WriteError)
		return 2
	}
	// finalizeApprovedCandidate sets WrittenPath on every approved write, so no row reaches this guard; it keeps an approval that wrote nothing from printing a line.
	if result.WrittenPath != "" {
		fmt.Fprintln(stderr, writtenPolicyLine(result.WrittenPath, result.WrittenIndex))
	}
	return 0
}

// writtenPolicyLine names the file an approval wrote and the step that reads it. A scan with no flag reads the default
// path, so only that path may be said to be read from disk. Any other path is read only with --project-config, so the
// line names that flag in the next step.
func writtenPolicyLine(path string, state configauthoring.IndexState) string {
	note := writtenIndexNote(state)
	if !shellword.Printable(path) {
		return "coach codesignal: wrote a policy whose name is not printed here, because it holds a character a terminal cannot show." + note + " A scan reads it only with --project-config and the same path; commit it to share it. Next: coach codesignal --baseline --project-config with that path."
	}
	if path == configauthoring.DefaultSuggestConfigRel {
		return fmt.Sprintf("coach codesignal: wrote %s%s. The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline", path, note)
	}
	word := shellword.Word(path)
	return fmt.Sprintf("coach codesignal: wrote %s%s. A scan reads it only with --project-config %s; commit it to share it. Next: coach codesignal --baseline --project-config %s", word, note, word, word)
}

// writtenIndexNote says what the written file does to the committed copy, if the index knows. A path the index holds no
// entry for is untracked; one it holds is replaced by the file. An index that could not be read says neither.
func writtenIndexNote(state configauthoring.IndexState) string {
	switch state {
	case configauthoring.IndexUntracked:
		return " (untracked)"
	case configauthoring.IndexTracked:
		return " (it replaces the committed copy)"
	default:
		return ""
	}
}
