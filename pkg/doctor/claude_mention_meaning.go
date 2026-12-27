package doctor

import (
	"bytes"
	"regexp"
	"strings"
)

// mentionPlaceholder is what stands for a name in a path that is no file's: <feature>, {feature}, or a * for any name.
// Brackets are none, since files are named [id] and [slug].
var mentionPlaceholder = regexp.MustCompile(`<[^<>]*>|\{[^{}]*\}|\*`)

// moreDocumentExtensions are those of documents that a mention loads and an import does not.
var moreDocumentExtensions = newNameSet(`.mdx .mdc`)

// meaningOfMention says what path means when no file has it. A mention loads a file of any kind, so any extension counts,
// which an import's does not (consensus panel rounds 26, Q1, and 27).
func meaningOfMention(path string) missingMeans {
	extension := strings.ToLower(mentionExtension(path))
	first, _, inFolder := strings.Cut(path, "/")
	isHidden := len(first) > 1 && first[0] == '.' && isASCIIAlphanumeric(first[1])
	switch {
	case holdsOtherSign([]byte(strings.ReplaceAll(path, "/@", "/"))):
		return meansNothing
	case hasDotPrefix([]byte(path)), documentExtensions[extension], moreDocumentExtensions[extension], configExtensions[extension] && !inFolder,
		isHidden && (extension != "" || !inFolder), extension != "" && inFolder && strings.Contains(path, "["):
		return meansFile
	case extension == "", !inFolder && (!textExtensions[extension] || wordExtensions[extension]):
		return meansNothing
	}
	return meansMaybe
}

// mentionExtension returns the extension of path's last name, or "" when what follows its last dot reads as no extension.
func mentionExtension(path string) string {
	extension := extensionOf([]byte(path))
	if len(extension) < 2 || len(extension) > maxMentionExtensionLength || !isASCIILetter(extension[1]) ||
		bytes.ContainsFunc(extension[1:], isNoWordCharacter) {
		return ""
	}
	return string(extension)
}

const maxMentionExtensionLength = 16

// isClearlyPath reports a path outside the tree that is clearly one: in the home folder, or with ../ or an extension.
func isClearlyPath(path string) bool {
	return strings.HasPrefix(path, "~/") || hasDotPrefix([]byte(path)) || mentionExtension(path) != ""
}
