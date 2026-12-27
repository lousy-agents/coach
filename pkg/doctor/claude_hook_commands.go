package doctor

import "encoding/json"

// hookCommands returns the words of each command that the hooks in settings run, and none when settings turn hooks off. It
// passes over each entry that is not in a form that Claude Code knows, as Claude Code does (Claude Code 2.1.358).
func hookCommands(settings []byte, tick func() bool) [][]string {
	commands := [][]string{}
	top := members(settings, tick)
	if off, isSet := top["disableAllHooks"]; isSet && string(off) != "false" {
		return commands
	}
	for _, groups := range members(top["hooks"], tick) {
		for _, group := range elements(groups, tick) {
			commands = append(commands, commandsOf(members(group, tick), tick)...)
		}
	}
	return commands
}

func commandsOf(group map[string]json.RawMessage, tick func() bool) [][]string {
	commands := [][]string{}
	if matcher, isSet := group["matcher"]; isSet && !isText(matcher) {
		return commands
	}
	for _, entry := range elements(group["hooks"], tick) {
		if hook := members(entry, tick); isCommandHook(hook) {
			commands = append(commands, commandWords(hook, tick))
		}
	}
	return commands
}

// commandWords returns the words of a command hook. One with args is run as it is, with no shell.
func commandWords(hook map[string]json.RawMessage, tick func() bool) []string {
	var command string
	var args []string
	if json.Unmarshal(hook["command"], &command) != nil {
		return nil
	}
	if json.Unmarshal(hook["args"], &args) == nil {
		return append(args, command)
	}
	return shellWords(command, tick)
}
