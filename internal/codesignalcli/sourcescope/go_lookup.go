package sourcescope

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// errGoNotFound is that no go command is named by a PATH entry that could be trusted.
var errGoNotFound = errors.New("go was not found on PATH outside the repository")

// goOutside finds the go command on path, looking only where the repository cannot have put one: an entry that is relative, that
// is under one of roots, or that is a link into one, is not looked in, and neither is a go that is itself a link into one. It
// returns the command, and path with those entries left out, which is the PATH the command runs with.
func goOutside(path string, roots ...string) (command, trustedPath string, err error) {
	real := make([]string, 0, len(roots))
	for _, root := range roots {
		real = append(real, resolved(root))
	}
	var kept []string
	for _, entry := range filepath.SplitList(path) {
		if !trustedEntry(entry, real) {
			continue
		}
		kept = append(kept, entry)
		if command == "" {
			command = goIn(entry, real)
		}
	}
	if command == "" {
		return "", "", errGoNotFound
	}
	return command, strings.Join(kept, string(filepath.ListSeparator)), nil
}

func trustedEntry(entry string, roots []string) bool {
	return filepath.IsAbs(entry) && !under(resolved(entry), roots)
}

func goIn(entry string, roots []string) string {
	candidate := filepath.Join(entry, "go")
	info, err := os.Stat(candidate)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 || under(resolved(candidate), roots) {
		return ""
	}
	return candidate
}

func resolved(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

func under(path string, roots []string) bool {
	for _, root := range roots {
		relative, err := filepath.Rel(root, path)
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
