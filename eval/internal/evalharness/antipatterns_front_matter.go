package evalharness

import "strings"

// withoutFrontMatter is the lines of a Markdown file after its front matter: a line of three dashes that opens the file,
// and the next one that closes it. GitHub renders that block as a table, so nothing in it is a heading. A file whose first
// line is not three dashes has none, and neither has one whose opening line is never closed, where the dashes are a
// thematic break.
func withoutFrontMatter(lines []string) []string {
	if len(lines) == 0 || !isFrontMatterFence(lines[0]) {
		return lines
	}
	for i := 1; i < len(lines); i++ {
		if isFrontMatterFence(lines[i]) {
			return lines[i+1:]
		}
	}
	return lines
}

func isFrontMatterFence(line string) bool {
	return strings.TrimRight(line, " \t\r") == "---"
}
