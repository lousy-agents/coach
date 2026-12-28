package noshow_test

import (
	"path"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// referenceTarget is where a link leads, resolved the plain way: a folder or a file inside the tree, or why not.
type referenceTarget struct {
	real       string
	isDir      bool
	outside    noshow.NoticeReason
	unresolved noshow.NoticeReason
}

func (t referenceTarget) dangling() bool {
	return t.unresolved == noshow.ReasonNotExist || t.unresolved == noshow.ReasonLoop
}

// target resolves the link at real by joining its text to its folder and following links again, as many as Linux
// allows.
func (t referenceTree) target(real string) referenceTarget {
	for range 40 {
		text := t.links[real]
		joined := path.Join(path.Dir(real), text)
		switch {
		case text == "":
			return referenceTarget{unresolved: noshow.ReasonInvalid}
		case strings.HasPrefix(text, "/"):
			return referenceTarget{outside: noshow.ReasonAbsolute}
		case joined == ".." || strings.HasPrefix(joined, "../"):
			return referenceTarget{outside: noshow.ReasonAboveRoot}
		case t.dirs[joined] || t.files[joined]:
			return referenceTarget{real: joined, isDir: t.dirs[joined]}
		}
		if _, isLink := t.links[joined]; !isLink {
			return referenceTarget{unresolved: noshow.ReasonNotExist}
		}
		real = joined
	}
	return referenceTarget{unresolved: noshow.ReasonLoop}
}
