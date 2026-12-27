package overlay

import (
	"io/fs"
	"path"
	"strings"
)

// resolve returns the path that name leads to with every link above it followed, and one at name itself too when
// followLast is set. It stops where nothing is, and keeps the rest of the name. isInside is false where a link leads out of
// the root or goes in circles, and real is then the path of name as it is.
func (t *tree) resolve(name string, followLast bool) (real string, isInside bool) {
	if t.links == nil {
		return name, true
	}
	at, rest := ".", name
	for hops := 0; rest != ""; {
		segment, after, _ := strings.Cut(rest, "/")
		next := path.Join(at, segment)
		if next == ".." {
			return name, false
		}
		at, rest = next, after
		if isLast := strings.Trim(rest, "/") == ""; isLast && !followLast {
			break
		}
		info, err := t.look(at)
		if err != nil || info.Mode()&fs.ModeSymlink == 0 {
			continue
		}
		text, err := t.readLink(at)
		if hops++; err != nil || hops > t.maxLinks || text == "" || strings.HasPrefix(text, "/") {
			return name, false
		}
		at, rest = path.Dir(at), text+"/"+rest
	}
	return at, true
}
