package doctor

import (
	"regexp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

const (
	projectFolderVariable = "${CLAUDE_PROJECT_DIR}"
	skillFolderVariable   = "${CLAUDE_SKILL_DIR}"
	argumentsKey          = "arguments"
)

// mentionArguments are the names that a command's or skill's frontmatter gives its arguments. isUnsure is set when the run
// cannot tell them.
type mentionArguments struct {
	names    []string
	isUnsure bool
}

// readMentionArguments reads the names from the frontmatter of text: the words of a text, or each text of a list.
func readMentionArguments(text []byte, tick func() bool) mentionArguments {
	block, found := claudefront.Find(text)
	if !found || !mayGiveKey(text[block.Start:block.End], []string{argumentsKey}) {
		return mentionArguments{}
	}
	keys, err := claudefront.Read(text[block.Start:block.End], tick)
	if err != nil {
		return mentionArguments{isUnsure: true}
	}
	read := mentionArguments{}
	value, _ := keys.Value(argumentsKey)
	keys.Strings(argumentsKey, func(name string, _ yamlblock.Span) bool {
		if value.IsList() {
			read.names = append(read.names, name)
		} else {
			read.names = append(read.names, strings.Fields(name)...)
		}
		return tick()
	})
	return read
}

// filledPlace is what Claude Code fills in whatever the frontmatter says: $ARGUMENTS, and an argument by its number.
// Another variable, such as ${CLAUDE_SESSION_ID}, reads as a placeholder.
var filledPlace = regexp.MustCompile(`\$ARGUMENTS|\$[0-9]+(?:\W|$)`)

// fills reports whether Claude Code fills in a part of path when the command or skill is used, so that nobody can say which
// file it names. Any other $ stays as it is written, as in the name of a route.
func (a mentionArguments) fills(path string) bool {
	return a.isUnsure || filledPlace.MatchString(path) || slices.ContainsFunc(a.names, func(name string) bool { return fillsNamed(path, name) })
}

// fillsNamed reports whether path holds a $ and name, with no letter, digit or _ after it.
func fillsNamed(path, name string) bool {
	for rest, found := path, name != ""; found; {
		if _, rest, found = strings.Cut(rest, "$"+name); found && (rest == "" || isNoWordCharacter(rune(rest[0]))) {
			return true
		}
	}
	return false
}

// placed returns path as it is from the root, when it starts with a variable that Claude Code fills in with a folder the run
// knows: the project's, or that of the skill in skillFolder, "" for a command, where that variable stays as it is written.
func placed(path, skillFolder string) string {
	if rest, found := strings.CutPrefix(path, projectFolderVariable+"/"); found {
		return "./" + rest
	}
	if rest, found := strings.CutPrefix(path, skillFolderVariable+"/"); found && skillFolder != "" {
		return "./" + joinRepoPath(skillFolder, rest)
	}
	return path
}
