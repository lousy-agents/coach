package evalharness

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
)

var markdownLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// headingAnchors is the anchors the headings of a Markdown file have, as GitHub renders them: only headings that are
// rendered count (a # line in a fenced or indented code block does not), an ATX heading or a setext one, and -1, -2 for a
// heading seen again.
func headingAnchors(path string) (map[string]bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	anchors := map[string]bool{}
	seen := map[string]int{}
	for _, heading := range headingTexts(string(content)) {
		anchor := slug(heading)
		if seen[anchor] > 0 {
			anchors[fmt.Sprintf("%s-%d", anchor, seen[anchor])] = true
		} else {
			anchors[anchor] = true
		}
		seen[anchor]++
	}
	return anchors, nil
}

// slug is a heading's anchor as GitHub makes it: the link's text for a link, lower case, each space a hyphen, and what is
// not a letter, a mark, a number, a connector such as _ or a hyphen dropped, whatever the script.
func slug(heading string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(markdownLink.ReplaceAllString(heading, "$1")) {
		switch {
		case r == ' ':
			out.WriteRune('-')
		case r == '-' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || unicode.Is(unicode.Pc, r):
			out.WriteRune(r)
		}
	}
	return out.String()
}
