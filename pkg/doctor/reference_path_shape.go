package doctor

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxPathExtension is the longest extension that marks a frontmatter value as a path.
const maxPathExtension = 10

// readsAsPath reports a frontmatter value that names one file or folder rather than a tool, a pattern or a list written
// as one string: it holds a / or ends in a short extension with a letter in it, which a version such as python3.11 has
// not, holds no glob character, comma or whitespace, and does not start with the @ of a package's scope (consensus panel
// rounds 18, Q2, and 19, Q9).
func readsAsPath(value []byte) bool {
	if bytes.HasPrefix(value, []byte("@")) || bytes.ContainsAny(value, "*?[{,") || bytes.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	extension := value[bytes.LastIndexByte(value, '.')+1:]
	return bytes.IndexByte(value, '/') >= 0 ||
		len(extension) <= maxPathExtension && hasExtension(value) && bytes.ContainsFunc(extension, unicode.IsLetter)
}

// hasScheme reports a target that starts with a letter, then letters, digits, "+", "-" or ".", then ":", as RFC 3986
// writes a scheme, so it is an address elsewhere (AC-10.2). A Windows drive path has one too, on every OS (DR-3).
func hasScheme(target string) bool {
	colon := strings.IndexByte(target, ':')
	if colon <= 0 || isDigit(target[0]) {
		return false
	}
	for i := range colon {
		if c := target[i]; !isASCIIAlphanumeric(c) && (i == 0 || c != '+' && c != '-' && c != '.') {
			return false
		}
	}
	return true
}

// hasPlaceholder reports a target that holds ${…} or {{…}}, which a template fills in (consensus panel round 18, Q7).
func hasPlaceholder(target string) bool {
	return holdsPair(target, "${", "}") || holdsPair(target, "{{", "}}")
}

func holdsPair(target, opening, closing string) bool {
	_, after, found := strings.Cut(target, opening)
	return found && strings.Contains(after, closing)
}

// isAbsoluteOrHome reports a path that starts at the root of a disk or in a home folder. ~ alone, which is never too
// long to resolve, is left to that.
func isAbsoluteOrHome(target string) bool {
	return strings.HasPrefix(target, "/") || strings.HasPrefix(target, "~/")
}

// isOutside reports a cleaned path that rises above the root.
func isOutside(clean string) bool { return clean == ".." || strings.HasPrefix(clean, "../") }

// maxNameCharacters is the longest file name the common file systems hold, counted as the widest of them does: Linux
// counts bytes, macOS and Windows characters.
const maxNameCharacters = 255

// hasTooLongName reports a path that holds a name longer than maxNameCharacters, which names no file on Linux, macOS or
// Windows, so the run asks nothing about it.
func hasTooLongName(target string) bool {
	for name := range strings.SplitSeq(target, "/") {
		if len(name) > maxNameCharacters && utf8.RuneCountInString(name) > maxNameCharacters {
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
