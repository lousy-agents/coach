package noshow

import "path"

// besideKind is what a path names from the folder of the command or skill.
type besideKind int8

const (
	besideNothing besideKind = iota
	besideFile
	// besideCommand is a command or skill, which the text likely names for its own sake, or by the name of a file that it
	// makes, as in "Write the plan to @plan.md" in plan.md.
	besideCommand
	// besideUndecided is a file that may be one, where a limit stopped the run before it saw every command and skill.
	besideUndecided
)

func (r *mentionReader) beside(name string) (besideKind, bool) {
	at := path.Join(folderOf(r.path), name)
	target, ok := r.find("./"+at, len(name) > maxImportTargetBytes)
	if !ok || name == "" || target.status != EdgeOK {
		return besideNothing, ok
	}
	if _, isCommand := r.mentions.firstPaths[target.real]; isCommand || r.isUnnamedCommand(at, target.real) {
		return besideCommand, true
	}
	if r.stopped {
		return besideUndecided, true
	}
	return besideFile, true
}

// readBeside notes a mention of a file that lies beside the command or skill. A path that starts with a variable names a
// folder of its own.
func (r *mentionReader) readBeside(token mentionToken, name string) (found, ok bool) {
	if name != token.path {
		return false, true
	}
	beside, ok := r.beside(name)
	return ok && r.noteBeside(beside, token), ok
}

// noteBeside notes a mention of what lies beside the command or skill, when it is a file that the text likely means to read.
func (r *mentionReader) noteBeside(beside besideKind, token mentionToken) bool {
	fault, isFile := map[besideKind]mentionFault{besideFile: mentionBeside, besideUndecided: mentionBesideUndecided}[beside]
	if isFile {
		r.note(fault, token, token.path)
	}
	return isFile
}
