package reviewrecords

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

func (s Store) checkDirectories() error {
	if s.Dir == "" || s.HeldDir == "" {
		return errors.New("both the committed and the held directory are needed")
	}
	dir, err := realPath(s.Dir)
	if err != nil {
		return err
	}
	held, err := realPath(s.HeldDir)
	if err != nil {
		return err
	}
	if within(held, dir) || inGitRepository(held) {
		return errors.New("the held directory must be outside the committed one and outside any git repository")
	}
	return nil
}

// ownValues collects this host's known values and the private word list. It fails when either could not be read,
// because a scan without them would look clean. No error names a value.
func (s Store) ownValues() (ownValues, error) {
	if len(s.Known) == 0 || slices.Contains(s.Known, "") {
		return nil, errors.New("the known private values of this host are missing or empty")
	}
	own := ownValues{}
	for _, value := range s.Known {
		own["known_value"] = append(own["known_value"], strings.ToLower(value))
	}
	if s.TermsFile == "" {
		return own, nil
	}
	path, err := realPath(s.TermsFile)
	if err != nil {
		return nil, fmt.Errorf("private terms: %w", err)
	}
	if inGitRepository(path) {
		return nil, errors.New("private terms: the list must be outside any git repository")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("private terms: %w", err)
	}
	if !utf8.Valid(data) {
		return nil, errors.New("private terms: the list is not UTF-8")
	}
	for line := range strings.Lines(strings.TrimPrefix(string(data), "\ufeff")) {
		if term := strings.TrimSpace(line); term != "" {
			own["private_term"] = append(own["private_term"], strings.ToLower(term))
		}
	}
	if len(own["private_term"]) == 0 {
		return nil, errors.New("private terms: the list is empty")
	}
	return own, nil
}

// realPath resolves the links in the part of path that exists.
func realPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if parent := filepath.Dir(absolute); errors.Is(err, fs.ErrNotExist) && parent != absolute {
		resolved, err = realPath(parent)
		return filepath.Join(resolved, filepath.Base(absolute)), err
	}
	return resolved, err
}

func within(path, dir string) bool {
	separator := string(filepath.Separator)
	return strings.HasPrefix(path+separator, strings.TrimSuffix(dir, separator)+separator)
}

func inGitRepository(path string) bool {
	for dir := path; ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}
