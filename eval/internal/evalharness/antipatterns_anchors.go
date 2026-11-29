package evalharness

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
)

var (
	atxHeading      = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	setextUnderline = regexp.MustCompile(`^ {0,3}(?:=+|-+)[ \t]*$`)
	fenceOpening    = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	markdownLink    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	notAParagraph   = regexp.MustCompile(`^(?:[-*+>|<]|[0-9]+[.)])`)
)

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

// headingTexts is the text of each heading of a Markdown document, in order.
func headingTexts(document string) []string {
	var (
		headings  []string
		paragraph []string
		fence     string
	)
	for _, line := range strings.Split(document, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if fence != "" {
			fence = fenceAfter(fence, line)
			continue
		}
		if opening := fenceOpening.FindStringSubmatch(line); opening != nil {
			fence, paragraph = opening[1], nil
			continue
		}
		if heading, ok := setextHeading(line, paragraph); ok {
			headings, paragraph = append(headings, heading), nil
			continue
		}
		if match := atxHeading.FindStringSubmatch(line); match != nil {
			headings, paragraph = append(headings, match[1]), nil
			continue
		}
		paragraph = paragraphAfter(paragraph, line)
	}
	return headings
}

// fenceAfter is the fence still open after a line inside one: a closing fence is the same character, at least as long.
func fenceAfter(fence, line string) string {
	closing := strings.TrimSpace(line)
	if closing != "" && strings.Trim(closing, fence[:1]) == "" && len(closing) >= len(fence) {
		return ""
	}
	return fence
}

func setextHeading(line string, paragraph []string) (string, bool) {
	if len(paragraph) == 0 || !setextUnderline.MatchString(line) {
		return "", false
	}
	return strings.Join(paragraph, " "), true
}

// paragraphAfter is the paragraph lines a setext underline would turn into a heading: a blank line ends the paragraph,
// and a line that starts a list, a quote, a table or markup is not one.
func paragraphAfter(paragraph []string, line string) []string {
	text := strings.TrimSpace(line)
	if text == "" || strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") || notAParagraph.MatchString(text) {
		return nil
	}
	return append(paragraph, text)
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
