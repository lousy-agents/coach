package initrepo

import (
	"path"
	"strings"
)

// dependedOn is the repository package that a dependency specification of the manifest in at leads to.
func dependedOn(at, spec string, dirOf map[string]string, packages map[string]manifest) (string, bool) {
	protocol, rest, found := strings.Cut(spec, ":")
	if !found {
		return "", false
	}
	switch protocol {
	case "workspace", "npm":
		if version := strings.LastIndex(rest, "@"); version > 0 {
			rest = rest[:version]
		}
		if dir, ok := dirOf[rest]; ok {
			return dir, true
		}
	case "file", "link", "portal":
	default:
		return "", false
	}
	dir := path.Join(at, rest)
	_, ok := packages[dir]
	return dir, ok
}

func packageNamed(specifier string, dirOf map[string]string) (string, bool) {
	for name, dir := range dirOf {
		if specifier == name || strings.HasPrefix(specifier, name+"/") {
			return dir, true
		}
	}
	return "", false
}
