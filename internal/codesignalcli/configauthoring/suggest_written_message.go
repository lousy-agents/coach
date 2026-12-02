package configauthoring

import (
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// legacyPolicyRel is the root policy a scan without --project-config falls back to while DefaultSuggestConfigRel is
// absent. Together with DefaultSuggestConfigRel it is every path that policy lookup reads.
const legacyPolicyRel = "project.json"

// suggestWrittenMessage says what was written and what reads it, chosen by the path written rather than by whether
// --output was passed, because an --output path can be one a scan reads. It is one line because it travels in the NDJSON
// envelope's message field, where a newline would print as a literal \n.
func suggestWrittenMessage(writtenPath string, index IndexState) string {
	switch filepath.ToSlash(writtenPath) {
	case DefaultSuggestConfigRel:
		return defaultPolicyWrittenMessage(index)
	case legacyPolicyRel:
		return suggestUsagePrefix + ": wrote " + legacyPolicyRel + ". " +
			"Scans that do not pass --project-config read this file while " + DefaultSuggestConfigRel + " is absent, " +
			`which turns on project analysis and report schema_version "2", and they warn that project.json is deprecated. ` +
			"To keep using it, move it to " + DefaultSuggestConfigRel + "."
	}
	word := shellword.Word(writtenPath)
	return suggestUsagePrefix + ": wrote " + word + ". " +
		"Scans do not read this file. " +
		"To use it, pass --project-config " + word + ", or move it to " + DefaultSuggestConfigRel + "."
}

func defaultPolicyWrittenMessage(index IndexState) string {
	return suggestUsagePrefix + ": wrote " + DefaultSuggestConfigRel + ". " +
		"Scans that do not pass --project-config read this file from now on. " +
		`It turns on project analysis and report schema_version "2". ` +
		defaultPolicyKeepOrRevert(index) +
		"Next: coach codesignal --baseline"
}

// defaultPolicyKeepOrRevert says how the written file stands against git and how to undo it. An index that could not be
// read says neither, since either claim could be false.
func defaultPolicyKeepOrRevert(index IndexState) string {
	switch index {
	case IndexUntracked:
		return "The file is not committed. It lists Go roots only, no layers. " +
			"Review or edit it, then commit it. Delete it to return to file-local scans. "
	case IndexTracked:
		return "It replaces the committed copy. It lists Go roots only, no layers. " +
			"Review or edit it, then commit it, or run git restore " + DefaultSuggestConfigRel + " to go back to the committed copy. "
	default:
		return "It lists Go roots only, no layers. Review or edit it, then commit it. "
	}
}
