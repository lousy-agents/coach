package evalharness

import (
	"regexp"
	"strings"
)

var (
	atxHeading      = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	setextUnderline = regexp.MustCompile(`^ {0,3}(?:=+|-+)[ \t]*$`)
	fenceOpening    = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	notAParagraph   = regexp.MustCompile(`^(?:[-*+>|<]|[0-9]+[.)])`)
)

// headingTexts is the text of each heading of a Markdown document, in order.
func headingTexts(document string) []string {
	var (
		headings  []string
		paragraph []string
		fence     string
	)
	for _, line := range withoutFrontMatter(strings.Split(document, "\n")) {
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
