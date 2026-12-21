package doctor

import "bytes"

// Path prefixes that mark a token as a path, at the start of a line and in the middle of one.
var (
	lineStartPathPrefixes = [][]byte{[]byte("./"), []byte("../"), []byte("/"), []byte("~/")}
	midLinePathPrefixes   = [][]byte{[]byte("./"), []byte("../"), []byte("~/")}
)

// looksLikePath reports whether a token's path, as written, is clearly a path; an escaped space changes neither a prefix
// nor an extension, so the answer is the one its unescaped path gives. At the start of a line a path prefix or an
// extension on its last segment marks it; in the middle of a line a relative or home prefix does, and a leading / only
// with an extension, so prose such as "the @/components alias" is not an absolute import.
func looksLikePath(path []byte, atLineStart bool) bool {
	extension := hasExtension(path[bytes.LastIndexByte(path, '/')+1:])
	if atLineStart {
		return extension || hasAnyPrefix(path, lineStartPathPrefixes)
	}
	if bytes.HasPrefix(path, []byte("/")) {
		return extension
	}
	return hasAnyPrefix(path, midLinePathPrefixes)
}

func hasAnyPrefix(path []byte, prefixes [][]byte) bool {
	for _, prefix := range prefixes {
		if bytes.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// hasExtension reports a name that ends with a dot and one or more ASCII letters or digits.
func hasExtension(name []byte) bool {
	end := len(name)
	start := end
	for start > 0 && isASCIIAlphanumeric(name[start-1]) {
		start--
	}
	return start < end && start > 0 && name[start-1] == '.'
}

func isASCIIAlphanumeric(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}
