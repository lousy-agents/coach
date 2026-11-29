package evalharness

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var headingLine = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*#*\s*$`)

// headingAnchors is the anchors the headings of a Markdown file have, as GitHub makes them: lower case, with what is not
// a letter, a digit, a space, a hyphen or an underscore dropped and each space a hyphen, and -1, -2 for a heading seen again.
func headingAnchors(path string) (map[string]bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	anchors := map[string]bool{}
	seen := map[string]int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		match := headingLine.FindStringSubmatch(scanner.Text())
		if match == nil {
			continue
		}
		anchor := slug(match[1])
		if seen[anchor] > 0 {
			anchors[fmt.Sprintf("%s-%d", anchor, seen[anchor])] = true
		} else {
			anchors[anchor] = true
		}
		seen[anchor]++
	}
	return anchors, scanner.Err()
}

func slug(heading string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			out.WriteRune('-')
		case r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r > 127:
			out.WriteRune(r)
		}
	}
	return out.String()
}
