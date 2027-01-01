// Package linktarget finds where a symbolic link ends, so that a link which leaves a folder's name space and comes
// back can be given as a path inside the folder. It looks at names and link text and opens no file.
package linktarget

import "strings"

// Text is a link's text taken apart.
type Text struct {
	// Start is the folder the walk starts from, such as "/" or `C:\`, or "" for the folder that holds the link.
	Start string
	// Segments are the names to walk, ".." included.
	Segments []string
	// Folder says that the text ends in a way that only a folder satisfies.
	Folder bool
}

// Parse takes a link's text apart, for a root on volume, which is "" where paths have none. It reports false for text
// that must not be looked at. On Windows that is everything but a relative path and a path on the root's own drive:
// looking at a network share sends this user's credentials to it.
func Parse(text, volume string, windows bool) (Text, bool) {
	if text == "" {
		return Text{}, false
	}
	if !windows {
		return Text{Start: startOf(strings.HasPrefix(text, "/"), "/"), Segments: segments(text), Folder: asksForFolder(text)}, true
	}
	text = strings.ReplaceAll(text, `\`, "/")
	drive := ""
	if len(text) >= 2 && text[1] == ':' {
		drive, text = text[:2], text[2:]
	}
	rooted := strings.HasPrefix(text, "/")
	switch {
	case !isDrive(volume), strings.HasPrefix(text, "//"), strings.HasPrefix(text, "/??/"):
		return Text{}, false
	case drive != "" && (!rooted || !strings.EqualFold(drive, volume)):
		return Text{}, false
	}
	return Text{Start: startOf(rooted, volume+`\`), Segments: segments(text), Folder: asksForFolder(text)}, true
}

func asksForFolder(text string) bool {
	return strings.HasSuffix(text, "/") || strings.HasSuffix(text, "/.")
}

func isDrive(volume string) bool {
	return len(volume) == 2 && volume[1] == ':'
}

func startOf(rooted bool, root string) string {
	if rooted {
		return root
	}
	return ""
}

func segments(text string) []string {
	var names []string
	for _, name := range strings.Split(text, "/") {
		if name != "" && name != "." {
			names = append(names, name)
		}
	}
	return names
}
