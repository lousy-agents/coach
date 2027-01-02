package reviewtasks

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// KeySearch finds a task's answer key in what an agent can read. Lines are only searched for before the author starts:
// afterwards the author may have written the same line as the reference solution, which is no leak.
type KeySearch struct {
	id     *regexp.Regexp
	files  map[string]string
	lines  map[string]string
	marker string
}

// minMarkerLine is the shortest line that identifies a key. Shorter ones, such as "return nil", are everywhere.
const minMarkerLine = 24

// NewKeySearch prepares the search. received is the tree the agent starts from, whose lines are no leak, and marker is
// the study's publication marker, or empty.
func NewKeySearch(task Task, received string, marker string) (KeySearch, error) {
	search := KeySearch{
		id: regexp.MustCompile(`(?:^|[^0-9A-Za-z_-])` + regexp.QuoteMeta(task.ID) + `(?:$|[^0-9A-Za-z_-])`), marker: marker,
		files: map[string]string{}, lines: map[string]string{},
	}
	known, err := linesUnder(received)
	if err != nil {
		return KeySearch{}, err
	}
	for _, line := range strings.Split(task.Request, "\n") {
		known[strings.TrimSpace(line)] = true
	}
	root := filepath.Join(task.Dir, "key")
	err = eachFile(root, func(path string, data []byte) {
		name, _ := filepath.Rel(root, path)
		if len(data) >= minMarkerLine {
			search.files[string(data)] = name
		}
		for _, line := range keyLines(data) {
			if !known[line] {
				search.lines[line] = name
			}
		}
	})
	return search, err
}

// Find returns the places in a tar archive that hold a part of the key. withLines is for the first arm of a session.
func (s KeySearch) Find(archive []byte, withLines bool) ([]string, error) {
	var found []string
	reader := tar.NewReader(bytes.NewReader(archive))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return slices.Compact(found), nil
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			return nil, err
		}
		if reason := s.leak(header.Name, data, withLines); reason != "" {
			found = append(found, header.Name+": "+reason)
		}
	}
}

func (s KeySearch) leak(name string, data []byte, withLines bool) string {
	if file, whole := s.files[string(data)]; whole {
		return "is key/" + file
	}
	if s.id.MatchString(name) || s.id.Match(data) {
		return "holds the task's ID"
	}
	if s.marker != "" && bytes.Contains(data, []byte(s.marker)) {
		return "holds the study's marker"
	}
	if withLines {
		for _, line := range keyLines(data) {
			if file, leaked := s.lines[line]; leaked {
				return "holds a line of key/" + file
			}
		}
	}
	return ""
}

// keyLines are a file's identifying lines, with a patch's + and - taken off so that a patch and its result compare.
func keyLines(data []byte) []string {
	var lines []string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "+-"))
		if len(line) >= minMarkerLine {
			lines = append(lines, line)
		}
	}
	return lines
}

func linesUnder(root string) (map[string]bool, error) {
	known := map[string]bool{}
	err := eachFile(root, func(_ string, data []byte) {
		for _, line := range keyLines(data) {
			known[line] = true
		}
	})
	return known, err
}

func eachFile(root string, visit func(path string, data []byte)) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if err == nil {
			visit(path, data)
		}
		return err
	})
}
