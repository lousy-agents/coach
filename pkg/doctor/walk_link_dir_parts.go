package doctor

import (
	"io/fs"
	"strings"
)

// dirPartKey names the folder part of a link's own text, everything before its last "/", read from the folder at.
type dirPartKey struct {
	at   int32
	text string
}

// dirPart is where a dirPartKey leads when reading it follows no link: the folder reached and the type of what is
// there. Links whose text shares a long folder part, such as "d/../" repeated thousands of times before each target,
// read it once per folder they sit in, so their cost is that of their last segment (review round 3, R3-M4).
type dirPart struct {
	at   int32
	mode fs.FileMode
}

// dirPartMemo is one resolution's use of the walker's dirParts: key is the part being read, and end where the cursor
// stands once the part is read.
type dirPartMemo struct {
	key     dirPartKey
	end     int
	pending bool
}

// startDirPart reuses what an earlier link's text learned when the link's own text begins with a folder part it read
// from the same folder, or marks the part to be kept once read.
func (r *linkResolution) startDirPart() dirPartMemo {
	cut := strings.LastIndexByte(r.text.text, '/')
	if r.done || r.hops != 1 || cut <= 0 {
		return dirPartMemo{}
	}
	key := dirPartKey{at: r.at, text: r.text.text[:cut]}
	if part, found := r.w.dirParts[key]; found {
		r.at, r.mode, r.text.read = part.at, part.mode, cut+1
		return dirPartMemo{}
	}
	return dirPartMemo{key: key, end: cut + 1, pending: true}
}

// keptDirPart stores memo's part once the cursor has read it, if no link was followed on the way, and returns what
// is still to be kept.
func (r *linkResolution) keptDirPart(memo dirPartMemo) dirPartMemo {
	if !memo.pending || r.done || r.hops != 1 || r.text.read != memo.end {
		return memo
	}
	r.w.dirParts[memo.key] = dirPart{at: r.at, mode: r.mode}
	return dirPartMemo{}
}
