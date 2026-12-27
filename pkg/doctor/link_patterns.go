package doctor

import (
	"slices"
	"strings"
)

// takesIn matches path with pattern, in which ** stands for any number of folders, or for all that is below one at its
// end, and a * for any part of one name.
func takesIn(pattern, path string) bool {
	segment, rest, more := strings.Cut(pattern, "/")
	name, below, isFolder := strings.Cut(path, "/")
	switch {
	case segment == "**" && !more:
		return path != ""
	case segment == "**":
		return takesIn(rest, path) || isFolder && takesIn(pattern, below)
	case !matchesName(segment, name) || more != isFolder:
		return false
	}
	return !more || takesIn(rest, below)
}

// restsAfter returns the patterns that take in, by its path from folder on, what pattern takes in below folder.
func restsAfter(pattern, folder string) []string {
	if folder == "" {
		return []string{pattern}
	}
	segment, rest, more := strings.Cut(pattern, "/")
	name, below, _ := strings.Cut(folder, "/")
	switch {
	case segment == "**" && !more:
		return []string{pattern}
	case segment == "**":
		rests := append(restsAfter(rest, folder), restsAfter(pattern, below)...)
		slices.Sort(rests)
		return slices.Compact(rests)
	case !more || !matchesName(segment, name):
		return nil
	}
	return restsAfter(rest, below)
}

// matchesName matches one name with pattern, in which each * stands for any part of it.
func matchesName(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	last := len(parts) - 1
	if last == 0 {
		return pattern == name
	}
	name, starts := strings.CutPrefix(name, parts[0])
	if !starts {
		return false
	}
	for _, part := range parts[1:last] {
		at := strings.Index(name, part)
		if at < 0 {
			return false
		}
		name = name[at+len(part):]
	}
	return strings.HasSuffix(name, parts[last])
}
