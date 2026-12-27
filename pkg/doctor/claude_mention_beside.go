package doctor

import "path"

// besideKind is what a path names from the folder of the command or skill.
type besideKind int8

const (
	besideNothing besideKind = iota
	besideFile
	// besideCommand is a command or skill, which the text likely names for its own sake, or by the name of a file that it
	// makes, as in "Write the plan to @plan.md" in plan.md.
	besideCommand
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
	return besideFile, true
}

// readBeside notes a mention of a file that lies beside the command or skill. A path that starts with a variable names a
// folder of its own.
func (r *mentionReader) readBeside(token mentionToken, name string) (found, ok bool) {
	if name != token.path {
		return false, true
	}
	beside, ok := r.beside(name)
	if !ok || beside != besideFile {
		return false, ok
	}
	r.note(mentionBeside, token, name)
	return true, true
}
