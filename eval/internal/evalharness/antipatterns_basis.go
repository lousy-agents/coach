package evalharness

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// basisProblems checks that each docs/ basis of the fixture exists in the checkout at repo, and that its anchor, when it has
// one, is a heading of that file. The schema can only judge the form of a basis; an issue pointer is not looked up.
func (a antipattern) basisProblems(repo string) []string {
	var problems []string
	for _, finding := range append(append([]expectedFinding{}, a.Expect.Bad...), a.Expect.Good...) {
		if problem := docsBasisProblem(repo, finding.Basis); problem != "" {
			problems = append(problems, problem)
		}
	}
	return problems
}

func docsBasisProblem(repo, basis string) string {
	path, anchor, hasAnchor := strings.Cut(basis, "#")
	if !strings.HasPrefix(path, "docs/") {
		return ""
	}
	root, err := checkoutOf(repo)
	if err != nil {
		return fmt.Sprintf("basis %q: %v", basis, err)
	}
	headings, err := headingAnchors(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		return fmt.Sprintf("basis %q: %s does not exist in %s", basis, path, root)
	}
	if hasAnchor && !headings[anchor] {
		return fmt.Sprintf("basis %q: %s has no heading with the anchor #%s", basis, path, anchor)
	}
	return ""
}

// checkoutOf is repo, or the checkout that holds the working directory: the nearest directory above it with the eval module.
func checkoutOf(repo string) (string, error) {
	if repo != "" {
		return repo, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for ; filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "eval", "go.mod")); err == nil {
			return dir, nil
		}
	}
	return "", fmt.Errorf("no checkout holds the working directory: pass --repo")
}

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
