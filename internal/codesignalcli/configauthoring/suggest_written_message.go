package configauthoring

import (
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// legacyPolicyRel is the root policy a scan without --project-config falls back to while DefaultSuggestConfigRel is
// absent. Together with DefaultSuggestConfigRel it is every path that policy lookup reads.
const legacyPolicyRel = "project.json"

// writtenPolicy is which policy the lookup reads, if any, is the file just written.
type writtenPolicy int

const (
	writtenNotRead writtenPolicy = iota
	writtenDefaultPolicy
	writtenLegacyPolicy
)

// writtenPolicyState is which policy the written file is and what the git index holds for it. The default policy's index
// entry is read at its canonical path, whatever spelling --output used.
func writtenPolicyState(root, writtenPath string) (writtenPolicy, IndexState) {
	policy := policyWrittenAt(root, writtenPath)
	indexPath := writtenPath
	if policy == writtenDefaultPolicy {
		indexPath = DefaultSuggestConfigRel
	}
	return policy, pathIndexState(gitrepo.RunBytes, root, indexPath)
}

// policyWrittenAt decides by file identity, not by spelling, so another letter case of a policy path on a
// case-insensitive filesystem still counts as that policy.
func policyWrittenAt(root, writtenPath string) writtenPolicy {
	written, err := os.Stat(filepath.Join(root, filepath.FromSlash(writtenPath)))
	if err != nil {
		return writtenNotRead
	}
	if sameFileAt(written, root, DefaultSuggestConfigRel) {
		return writtenDefaultPolicy
	}
	if sameFileAt(written, root, legacyPolicyRel) {
		return writtenLegacyPolicy
	}
	return writtenNotRead
}

func sameFileAt(written os.FileInfo, root, rel string) bool {
	policy, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil && os.SameFile(written, policy)
}

// suggestWrittenMessage says what was written and what reads it, chosen by which policy the written file is rather than by
// whether --output was passed, because an --output path can be one a scan reads. It is one line because it travels in the
// NDJSON envelope's message field, where a newline would print as a literal \n.
func suggestWrittenMessage(writtenPath string, policy writtenPolicy, index IndexState) string {
	switch policy {
	case writtenDefaultPolicy:
		return defaultPolicyWrittenMessage(index)
	case writtenLegacyPolicy:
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
