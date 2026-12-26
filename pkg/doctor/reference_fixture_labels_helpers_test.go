package doctor_test

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing/fstest"

	. "github.com/onsi/gomega"
)

// placedReference is one reference in the fixture repository: the file and line it is on, and its target as written.
type placedReference struct {
	path   string
	line   int
	target string
}

// labels are what the fixture's labels say: where each broken reference is, and the lines whose references are fine, by
// why.
type labels struct {
	broken []placedReference
	fine   map[string][]placedReference
	// unlabelled are the lines that hold a reference and no label.
	unlabelled []placedReference
}

var (
	labelPattern         = regexp.MustCompile(` *«(broken|fine) ([^»]*)»`)
	referenceLinePattern = regexp.MustCompile(`\]\(|^(see|references|requires): *[^ ]`)
)

// labelledTree takes the labels out of files and returns the tree git commits with what the labels said.
func labelledTree(files map[string]string) (fstest.MapFS, labels) {
	return treeLabelledFor(files, referenceLinePattern)
}

// treeLabelledFor is labelledTree for a fixture that needs a label on each line needsLabel matches.
func treeLabelledFor(files map[string]string, needsLabel *regexp.Regexp) (fstest.MapFS, labels) {
	tree, said := fstest.MapFS{}, labels{fine: map[string][]placedReference{}}
	for name, content := range files {
		lines := strings.Split(strings.NewReplacer("'''", "```", "''", "`", "%%", "``").Replace(content), "\n")
		for i, line := range lines {
			said.read(name, i+1, line, needsLabel)
			lines[i] = labelPattern.ReplaceAllString(line, "")
		}
		tree[name] = textFile(strings.Join(lines, "\n"))
	}
	return tree, said
}

func (l *labels) read(name string, line int, text string, needsLabel *regexp.Regexp) {
	found := labelPattern.FindAllStringSubmatch(text, -1)
	if len(found) == 0 && needsLabel.MatchString(text) {
		l.unlabelled = append(l.unlabelled, placedReference{path: name, line: line, target: text})
	}
	for _, label := range found {
		if label[1] == "broken" {
			l.broken = append(l.broken, placedReference{path: name, line: line, target: label[2]})
			continue
		}
		l.fine[label[2]] = append(l.fine[label[2]], placedReference{path: name, line: line})
	}
}

var naiveLink = regexp.MustCompile(`\]\(<?([^)>"]+?)>?( "[^"]*")?\)`)

// naiveChecker reports each line of an instruction file whose link names, as written, no path in the checkout at dir:
// what a checker reports that knows nothing of code, addresses, git-ignore or submodules.
func naiveChecker(dir string, files []string) []placedReference {
	flagged := []placedReference{}
	for _, name := range files {
		flagged = append(flagged, naiveCheckOf(dir, name)...)
	}
	return flagged
}

func naiveCheckOf(dir, name string) []placedReference {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	Expect(err).NotTo(HaveOccurred())
	folder := filepath.Join(dir, filepath.FromSlash(path.Dir(name)))
	var flagged []placedReference
	for i, line := range strings.Split(string(data), "\n") {
		if naiveLinkIsMissing(folder, line) {
			flagged = append(flagged, placedReference{path: name, line: i + 1})
		}
	}
	return flagged
}

func naiveLinkIsMissing(folder, line string) bool {
	link := naiveLink.FindStringSubmatch(line)
	if link == nil {
		return false
	}
	_, err := os.Stat(filepath.Join(folder, filepath.FromSlash(link[1])))
	return err != nil
}
