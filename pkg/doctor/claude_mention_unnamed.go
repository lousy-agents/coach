package doctor

import (
	"path"
	"strings"
)

// readUnnamed notes a path that no file has, name, which the finding shows as shown, unless it means none, or an ignore
// rule or a submodule explains why it is not there, as for doctor/broken-reference (consensus panel round 27).
func (r *mentionReader) readUnnamed(token mentionToken, name, shown string) bool {
	meaning := meaningOfMention(name)
	if meaning == meansNothing {
		name = string(leadingPath([]byte(name)))
		meaning = meaningOfMention(name)
	}
	if meaning == meansNothing {
		return true
	}
	if fate := r.fateOf(missingPath{at: path.Clean(name), plain: true}); fate == missingExcused || fate == missingIgnored || r.err != nil {
		return r.err == nil
	}
	fault := mentionMissing
	if strings.Contains(shown, `\`) {
		fault = mentionMissingBackslash
	}
	r.note(fault, token, shown)
	if meaning == meansMaybe {
		folder, _, _ := strings.Cut(name, "/")
		first, ok := r.find(folder, false)
		if !first.mode.IsDir() {
			r.reading.broken[len(r.reading.broken)-1].fault = mentionMaybe
		}
		return ok
	}
	return true
}
