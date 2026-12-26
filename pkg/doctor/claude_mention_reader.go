package doctor

import (
	"strings"
	"sync"
)

// mentionReader reads the @ mentions in text, that of the command or skill at path.
type mentionReader struct {
	*walker
	path string
	// skillFolder is the folder of a skill, "" for a command.
	skillFolder string
	text        []byte
	place       lineCursor
	// plain is where the text is no code and no comment, and arguments what the frontmatter names, each worked out when a
	// mention first needs it.
	plain     func() plainText
	arguments func() mentionArguments
	reading   mentionReading
}

// readMentions looks at each mention in text from the byte body on. Claude Code reads a path from the folder the session
// starts in, here the root (Claude Code 2.1.358; consensus panel round 26, Q1).
func (w *walker) readMentions(path string, text []byte, body int) mentionReading {
	reader := newMentionReader(w, path, text, body)
	meter := workMeter{tick: w.tick}
	tokens, leftOut := findMentions(text, body, w.limits.MaxEdges, meter.charge)
	for _, token := range tokens {
		if !w.tick() || !reader.read(token) {
			return mentionReading{}
		}
	}
	reader.reading.leftOut = leftOut
	return reader.reading
}

func newMentionReader(w *walker, path string, text []byte, body int) mentionReader {
	meter := workMeter{tick: w.tick}
	reader := mentionReader{
		walker: w, path: path, text: text, place: newLineCursor(text),
		plain:     sync.OnceValue(func() plainText { return findPlainText(text, body, meter.charge) }),
		arguments: sync.OnceValue(func() mentionArguments { return readMentionArguments(text, w.tick) }),
	}
	if isSkillCommand(path) {
		reader.skillFolder = folderOf(path)
	}
	return reader
}

// nameOf returns the path that token names, from the root. isKnown is false when Claude Code fills in a part of it.
func (r *mentionReader) nameOf(token mentionToken) (name string, isKnown bool) {
	name = placed(token.path, r.skillFolder)
	return name, !strings.Contains(name, "$") || !r.arguments().fills(name)
}

// read returns false when the run must stop.
func (r *mentionReader) read(token mentionToken) bool {
	name, isKnown := r.nameOf(token)
	if !isKnown {
		return true
	}
	target, ok := r.find(name, token.tooLong)
	switch {
	case !ok:
		return false
	case token.isGlued:
		if target.status == EdgeOK && !r.isHidden(token) {
			r.note(mentionGlued, token, token.path)
		}
	case target.failure.Code != "":
		r.reading.failures = append(r.reading.failures, target.failure)
	case mentionPlaceholder.MatchString(strings.TrimPrefix(name, skillFolderVariable)):
	case isExternalStatus(target.status):
		return r.readOutside(token, name, target.status)
	case target.status == EdgeMissingTarget && !r.isHidden(token):
		return r.readMissing(token, name)
	}
	return true
}

// find looks for the file that name names from the root.
func (r *mentionReader) find(name string, tooLong bool) (importTarget, bool) {
	if tooLong {
		return importTarget{status: EdgeMissingTarget}, true
	}
	return r.resolveImportTarget(".", cleanedImport(name))
}

func (r *mentionReader) isHidden(token mentionToken) bool { return !r.plain().holds(token.start) }

func (r *mentionReader) note(fault mentionFault, token mentionToken, name string) {
	r.reading.broken = append(r.reading.broken, r.broken(fault, token, name))
}

func (r *mentionReader) broken(fault mentionFault, token mentionToken, name string) brokenMention {
	written := r.text[token.start:token.end]
	at := Range{}
	at.StartLine, at.StartColumn = r.place.positionOf(token.start)
	// Another mention may stand inside one in quotes, so the cursor stays at the start.
	end := r.place
	at.EndLine, at.EndColumn = end.positionOf(token.end)
	return brokenMention{
		fault: fault, subject: cutRepositoryText([]byte(name)), evidence: cutRepositoryText(written[:quotedLength(len(written))]),
		at: at,
	}
}
