package noshow

// isJudgment holds the problems that noshow cannot be sure of: with a key that VS Code reads and another tool may not read
// the same way, and with what the text may not mean as a key or as several patterns.
var isJudgment = setOf(keyNotYAML, keyUnquotedStar, keyTextAfterQuotes, keyReadsDiffer, keyNotClosed, keyNeverClosed, keyOtherTool, keySeveralSpaced)

// isPatternStatus holds the problems with one pattern of a rule.
var isPatternStatus = setOf(keyListBracket, keyCurlyQuote, keyInnerQuote, keySeveralLines, keyTakenComment, keyLeadingDot, keyParentFolder, keySeveralSpaced)

// effectOnFiles and effectOnRule end what a finding says of one pattern.
var (
	effectOnFiles = map[patternReach]string{
		reachesNone: " so the pattern matches none of the files it is meant for.",
		reachesFew:  " so the pattern matches few or none of the files it is meant for.",
	}
	effectOnRule = map[patternReach]string{
		reachesNone: " Claude Code never loads this rule.",
		reachesFew:  " Claude Code loads this rule for few of the files it is meant for, if any.",
		reachesAll:  " The rule still loads for its other patterns.",
	}
)

// These end what a finding says is wrong, as each kind of problem has the same effect.
const (
	loadsForEveryFile = " so it ignores paths and loads the rule for every file."
	neverApplies      = " so no file you work on in VS Code brings these instructions in."
	quotedPatterns    = `Write each pattern in straight double quotes, from the folder that holds .claude and with no ./ or ../ in front, as in paths: ["src/**", "**/*.ts"].`
	quotedApplyTo     = `Write the patterns as one text in double quotes, with commas between them, as in applyTo: "**/*.ts,**/*.tsx".`
)

// keyTexts say what is wrong with a key and what to do about it. A rule loads for every file when its paths are not read, and
// a Copilot instruction file for none.
var keyTexts = map[keyStatus]findingText{
	keyUnparsed: {
		problem:     "Claude Code cannot parse this rule's frontmatter as YAML," + loadsForEveryFile,
		remediation: `Make the frontmatter valid YAML. Put double quotes around each pattern, as in - "**/*.ts": without them, one that starts with *, { or [ is not text in YAML. Several patterns are one text, as in paths: "src/**,lib/**", or a list. If paths is right already, the mistake is in another key, or a --- inside the frontmatter ends it early. If the rule is meant for every file, remove paths.`,
	},
	keyTooLong: {
		problem:     "This rule's frontmatter is longer than the 65,536 characters Claude Code reads," + loadsForEveryFile,
		remediation: "Shorten the frontmatter, for example by moving its text below the closing --- line.",
	},
	keyNotInMapping: {
		problem:     "This rule's frontmatter is not one set of YAML keys and values, which Claude Code needs," + loadsForEveryFile,
		remediation: "Write each key on a line of its own as key: value, with a space after the colon, and with no list item, text or ... line beside the keys.",
	},
	keyHasNoText: {
		problem:     "The paths key of this rule holds no text, only empty items or what YAML reads as a number, true or false, or keys, and Claude Code takes only text as a pattern," + loadsForEveryFile,
		remediation: `Give paths one or more patterns in double quotes, as in paths: "src/**/*.ts". If the rule is meant for every file, remove paths.`,
	},
	keyCutEarly: {
		problem:     "Claude Code ends this rule's frontmatter at the first --- after the opening one, wherever it stands in a line, and here one stands above paths," + loadsForEveryFile,
		remediation: "Take that --- out of the lines above paths, or write it as one dash. Quotes around it do not help.",
	},
	keyNeverClosed: {
		problem:     "No line of --- closes this rule's frontmatter, so Claude Code reads no paths from it and loads the rule for every file.",
		remediation: "Add a line of --- after the last key. If these lines are not meant as frontmatter, start the file with something other than ---.",
	},
	keyWrongName: {
		problem:     "Claude Code reads only the key paths, in small letters, to tell which files a rule is for. This rule has another form of the name in its place, so it loads the rule for every file.",
		remediation: `Name the key paths, as in paths: "src/**/*.ts". If the rule is meant for every file, remove the key.`,
	},
	keyOtherTool: {
		problem:     "This rule has no paths, only the key that another tool uses to tell which files a rule is for. Claude Code does not read that key, so it loads the rule for every file.",
		remediation: "Claude Code reads only `paths`. Add it beside the other tool's key, as in paths: \"src/**/*.ts\".",
	},
	keyListBracket: {
		problem:     "Claude Code takes the brackets of a list as part of the pattern here, since YAML cannot read the list,",
		remediation: quotedPatterns,
	},
	keyCurlyQuote: {
		problem:     "Claude Code takes a curly quote as part of the pattern, since only straight quotes are quotes in YAML,",
		remediation: quotedPatterns,
	},
	keyInnerQuote: {
		problem:     "Claude Code takes a quote as part of this pattern, since the quotes do not go around the whole value,",
		remediation: quotedPatterns,
	},
	keySeveralLines: {
		problem:     "Claude Code takes these lines as one pattern, with the line end in it,",
		remediation: quotedPatterns,
	},
	keyTakenComment: {
		problem:     "Claude Code takes the comment after this pattern as part of it, since the pattern has no quotes,",
		remediation: quotedPatterns + " Put the comment after that, or on a line of its own.",
	},
	keyLeadingDot: {
		problem:     "This pattern starts with ./, and Claude Code compares it with paths that do not,",
		remediation: quotedPatterns,
	},
	keyParentFolder: {
		problem:     "This pattern goes up a folder with .., and Claude Code compares it only with paths below the folder that holds .claude,",
		remediation: quotedPatterns + " A rule for files outside that folder goes into the .claude/rules of a folder that holds them.",
	},
	keySeveralSpaced: {
		problem:     "Claude Code takes these patterns with a space between them as one pattern,",
		remediation: quotedPatterns,
	},
	keyIsList: {
		problem:     "This applyTo is a list to VS Code, which takes only text there," + neverApplies,
		remediation: quotedApplyTo,
	},
	keyIsMapping: {
		problem:     "This applyTo is a mapping to VS Code, which takes only text there," + neverApplies,
		remediation: quotedApplyTo,
	},
	keyNotRead: {
		problem:     "VS Code finds no applyTo in this file's frontmatter, though one is written there," + neverApplies,
		remediation: quotedApplyTo + " Put it on a line of its own at the left margin, with a space after the colon, close every quote and bracket in the lines above it, and put any value above it that starts with a quote, [ or { in quotes as a whole.",
	},
	keyNotYAML: {
		problem:     "VS Code reads this applyTo, but the frontmatter is not valid YAML, so another tool that reads the file, such as Copilot on GitHub.com, may read no applyTo or another one.",
		remediation: `Put double quotes around the value, as in applyTo: "**/*.ts", give each key once, and quote any other value that holds a colon and a space or starts with a special character. If this line is right already, the mistake is in another line: a backslash in double quotes is written twice.`,
	},
	keyUnquotedStar: {
		problem:     "This applyTo starts with * and has no quotes, which is not valid YAML. VS Code and Copilot CLI 1.0.63 read it; GitHub.com's reader is not known.",
		remediation: `Put double quotes around the value, as in applyTo: "**/*.ts", which reads the same everywhere.`,
	},
	keyTextAfterQuotes: {
		problem:     "VS Code reads only the text in the first quotes of this applyTo and drops the rest of the line, and the line is not valid YAML, so another tool that reads the file, such as Copilot on GitHub.com, may read no applyTo or another one.",
		remediation: quotedApplyTo,
	},
	keyReadsDiffer: {
		problem:     "VS Code reads a different value from this applyTo than a YAML parser does, so Copilot may apply the file to other files in one place than in another.",
		remediation: `Write the value as plain text in double quotes, as in applyTo: "**/*.ts", with no anchor, alias, tag or merge key.`,
	},
	keyNotClosed: {
		problem:     "This file's frontmatter has no closing --- line. VS Code reads its applyTo all the same, but another tool that reads the file, such as Copilot on GitHub.com, may take it for text.",
		remediation: "Add a line of --- after the last key.",
	},
}
