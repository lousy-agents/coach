package noshow

// mentionText is what a finding says of a mention. severity and confidence are set where it does not block, since the run
// cannot tell what the text means.
type mentionText struct {
	findingText
	severity   Severity
	confidence Confidence
}

const (
	// missingMention and fixMissingMention are the consensus panel's words (round 27). The advice tells a text that reads the
	// file from one that writes it first, or an agent may point the writing at a command of that name.
	missingMention    = "This @ mention names a file that is not in the repository, so Claude Code loads nothing for it when this command or skill is used, and runs the rest of the prompt. Noshow cannot tell a file meant to be loaded from one the prompt means to create."
	fixMissingMention = "If the text reads this file and the path is wrong, fix the path, written from the repository's root: Claude Code reads it from the folder the session starts in. If a step creates or changes the file, or it is optional, the mention can stay: Claude Code loads it on any run where the file exists when the command or skill is used. If the name is only an example, write it without the @, or as a placeholder such as @src/<file>.ts. Do not create a file only to clear this finding." + notAMention
	// notAMention ends the advice for a name that may be something else, since an agent that is only told how to make it load
	// may add a junk file.
	notAMention = " If this is not meant as a file, such as a package, decorator, path alias, email address or example, put it in a code span whose backticks touch it, as in `@scope/name.js`; noshow then takes it for an example."
	quotedPath  = `Put a path that holds a space in double quotes, as in @"docs/my notes.md".`
)

var mentionTexts = map[mentionFault]mentionText{
	mentionMissing: {findingText{problem: missingMention, remediation: fixMissingMention}, SeverityMedium, ConfidenceMedium},
	mentionMaybe: {findingText{problem: missingMention,
		remediation: "Noshow cannot tell whether this is a mention or prose that starts with @. " + fixMissingMention}, SeverityLow, ConfidenceLow},
	mentionMissingBackslash: {findingText{
		problem:     missingMention + " A backslash between folders is not portable: Claude Code on macOS and Linux takes it for a part of the name.",
		remediation: "Write / between folders, on Windows too. " + fixMissingMention,
	}, SeverityMedium, ConfidenceMedium},
	mentionBeside: {findingText: findingText{
		problem:     "This @ mention names a file from the folder of this command or skill, but Claude Code finds no file by that path, so it loads nothing for it.",
		remediation: "Claude Code reads this path from the folder the session starts in; write it from the repository's root.",
	}},
	mentionBesideUndecided: {findingText{
		problem:     "This @ mention names a file from the folder of this command or skill, but Claude Code finds no file by that path, so it loads nothing for it. Noshow did not see every command and skill, and a notice in this report says why, so it could not tell whether that file is one itself, which the text may only name.",
		remediation: "If the text reads that file, write it from the repository's root: Claude Code reads this path from the folder the session starts in. If the text only names a command or skill, or a file to make, the mention can stay.",
	}, SeverityMedium, ConfidenceMedium},
	mentionBackslash: {findingText: findingText{
		problem:     "This @ mention has a backslash where the path of a file in the repository has a /, and Claude Code loads nothing for it on macOS and Linux.",
		remediation: "Write / between folders, on Windows too.",
	}},
	mentionEscapedSpace: {findingText: findingText{
		problem:     "This @ mention has a backslash before a space in the path of a file in the repository. Claude Code ends the path at the space all the same, so it loads nothing for it.",
		remediation: quotedPath,
	}},
	mentionSpaced: {findingText{
		problem:     "The path of a file in the repository goes on after a space in this @ mention, but Claude Code ends the path at the space, so it does not load the file.",
		remediation: quotedPath,
	}, SeverityMedium, ConfidenceMedium},
	mentionGlued: {findingText{
		problem:     "This @ stands right after another character, such as a bracket, a quote or *. The path is that of a file in the repository, but Claude Code reads a mention only at the start of a line or after white space, so it loads nothing for it.",
		remediation: "If the file is meant to be loaded, put a space before the @. If it is only named, leave out the @, or put it in a code span.",
	}, SeverityMedium, ConfidenceMedium},
	mentionTrailing: {findingText{
		problem:     "Text goes on right after the path in this @ mention. The path is that of a file in the repository, but Claude Code reads up to the next white space, finds no file by that longer name, and loads nothing.",
		remediation: "If the file is meant to be loaded, put a space after its path. To load only some lines, end the path in #L10-20. " + quotedPath,
	}, SeverityMedium, ConfidenceMedium},
	mentionAlias: {findingText{
		problem:     "This is likely a path alias, such as @/ in a web project, since the repository holds the rest of its path, but Claude Code reads it as an @ mention of an absolute path outside the repository, so it does not load the file.",
		remediation: "Noshow cannot tell whether this is a mention or prose that starts with @. If it is meant as a file, write its path from the repository's root, with no / in front." + notAMention,
	}, SeverityLow, ConfidenceLow},
}
