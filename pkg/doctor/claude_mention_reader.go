package doctor

import (
	"bytes"
	"strings"
)

// mentionReader reads the @ mentions in the command or skill at path.
type mentionReader struct {
	*walker
	path    string
	reading mentionReading
}

// readMentions looks at each of found, the mentions of the command or skill at path. Claude Code reads them from the folder
// the session starts in, here the root (Claude Code 2.1.358; consensus panel round 26, Q1).
func (w *walker) readMentions(path string, found importTokens) mentionReading {
	reader := mentionReader{walker: w, path: path, reading: mentionReading{leftOut: found.leftOut}}
	for _, token := range found.tokens {
		if !w.tick() || !reader.read(token) {
			return mentionReading{}
		}
	}
	return reader.reading
}

// read returns false when the run must stop. A path that holds a $ is not looked at: Claude Code fills in arguments and
// folders there when the file is used.
func (r *mentionReader) read(token importToken) bool {
	if strings.Contains(token.target+token.uncut, "$") {
		return true
	}
	target, cause, ok := r.importTokenTarget(".", token)
	switch {
	case !ok:
		return false
	case target.failure.Code != "":
		r.reading.failures = append(r.reading.failures, target.failure)
	case isExternalStatus(target.status):
		return r.readOutside(token, target.status)
	case token.hidden:
	case token.uncut != "" && loadsNothing(token.target, target.status):
		r.reading.note(mentionBackslash, token, token.uncut)
	case target.status == EdgeOK && bytes.Contains(token.written, []byte(`\ `)):
		r.reading.note(mentionBackslash, token, token.target)
	case target.status == EdgeMissingTarget && cause != causeMarks:
		return r.readMissing(token)
	}
	return true
}

func (r *mentionReader) readOutside(token importToken, status EdgeStatus) bool {
	isBeside, ok := false, true
	if status == EdgePathTraversal && !token.hidden {
		isBeside, ok = r.noteBeside(token)
	}
	if !isBeside {
		r.reading.noteOutside(token, status)
	}
	return ok
}

// noteBeside notes a mention that names a file from the folder of the command or skill, if it does.
func (r *mentionReader) noteBeside(token importToken) (isBeside, ok bool) {
	beside, ok := r.resolveImportTarget(folderOf(r.path), cleanedImport(token.name()))
	if isBeside = ok && beside.status == EdgeOK && !token.tooLong; isBeside {
		r.reading.note(mentionBeside, token, token.name())
	}
	return isBeside, ok
}

func (r *mentionReader) readMissing(token importToken) bool {
	if isBeside, ok := r.noteBeside(token); isBeside || !ok {
		return ok
	}
	edge, isMeant, ok := r.missingEdge(".", token, importEdge{})
	if isMeant {
		r.reading.note(mentionMissing, token, token.name())
		r.reading.broken[len(r.reading.broken)-1].isSoft = edge.sureness == maybeImport
	}
	return ok
}
