package doctor

import "bytes"

// These are the marks of ASCII between two paths: separatingMarks set the second apart from any text before them, and
// joiningMarks, which a name can hold too, only from a path. openingMarks are those of them that are no part of the text of
// the path before them.
const (
	separatingMarks = ".,;:!?()[]{}<>*~|\"'+&"
	joiningMarks    = separatingMarks + "/_-="
	openingMarks    = ",;|+&/-=([{<>"
)

// joinedTexts returns where each of the paths in written, a token's text after its @, stands, without the @ before the path
// and the marks that only lead up to the next.
func joinedTexts(written []byte) []byteRange {
	written = withoutSection(written)
	texts, start := []byteRange{}, 0
	for at := 1; at < len(written); at++ {
		if !startsJoinedPath(written, start, at) {
			continue
		}
		end := start + len(bytes.TrimRight(written[start:at], openingMarks))
		texts = append(texts, byteRange{start, max(end, start+1)})
		start = at + 1
	}
	return append(texts, byteRange{start, len(written)})
}

// startsJoinedPath reports an @ at at that a path follows, and that the text from start on before it does not go on with.
func startsJoinedPath(written []byte, start, at int) bool {
	if written[at] != '@' || !startsPath(written[at+1:min(len(written), at+3)]) {
		return false
	}
	return isOneOf(written[at-1], separatingMarks) || endsInTextExtension(bytes.TrimRight(written[start:at], joiningMarks))
}

func isOneOf(c byte, marks string) bool { return bytes.IndexByte([]byte(marks), c) >= 0 }
